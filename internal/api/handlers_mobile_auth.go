package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/KOPElan/mingyue/internal/ratelimit"
	"github.com/KOPElan/mingyue/internal/store"
)

const (
	pairCodeTTL         = 120 * time.Second
	webviewCodeTTL      = 30 * time.Second
	maxMobileStateItems = 256
)

type pairCodeEntry struct {
	UserID     int64
	Username   string
	Scope      string
	ExpireDays int
	ExpiresAt  time.Time
}

type mediaTicketEntry struct {
	User      store.User
	Scope     string
	ExpiresAt time.Time
}

type webviewCodeEntry struct {
	UserID    int64
	Username  string
	Next      string
	ExpiresAt time.Time
}

type mobileAuthState struct {
	mu           sync.Mutex
	pairCodes    map[string]*pairCodeEntry
	mediaTickets map[string]*mediaTicketEntry
	webviewCodes map[string]*webviewCodeEntry
}

func newMobileAuthState() *mobileAuthState {
	return &mobileAuthState{
		pairCodes:    make(map[string]*pairCodeEntry),
		mediaTickets: make(map[string]*mediaTicketEntry),
		webviewCodes: make(map[string]*webviewCodeEntry),
	}
}

func randomHexToken(prefix string, byteLen int) (string, error) {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(buf), nil
}

func prunePairCodes(m map[string]*pairCodeEntry, now time.Time) {
	for k, v := range m {
		if now.After(v.ExpiresAt) {
			delete(m, k)
		}
	}
}

func pruneMediaTickets(m map[string]*mediaTicketEntry, now time.Time) {
	for k, v := range m {
		if now.After(v.ExpiresAt) {
			delete(m, k)
		}
	}
}

func pruneWebviewCodes(m map[string]*webviewCodeEntry, now time.Time) {
	for k, v := range m {
		if now.After(v.ExpiresAt) {
			delete(m, k)
		}
	}
}

func (m *mobileAuthState) createPairCode(entry *pairCodeEntry) (string, error) {
	code, err := randomHexToken("", 16)
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	m.mu.Lock()
	defer m.mu.Unlock()
	prunePairCodes(m.pairCodes, now)
	if len(m.pairCodes) >= maxMobileStateItems {
		return "", errors.New("当前活跃配对请求过多，请稍后再试")
	}
	m.pairCodes[code] = entry
	return code, nil
}

func (m *mobileAuthState) consumePairCode(code string) (*pairCodeEntry, bool) {
	now := time.Now().UTC()
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.pairCodes[code]
	if !ok {
		return nil, false
	}
	delete(m.pairCodes, code)
	if now.After(entry.ExpiresAt) {
		return nil, false
	}
	return entry, true
}

func (m *mobileAuthState) createMediaTicket(user store.User, scope string, ttl time.Duration) (string, time.Time, error) {
	ticket, err := randomHexToken("mt_", 24)
	if err != nil {
		return "", time.Time{}, err
	}
	now := time.Now().UTC()
	exp := now.Add(ttl)
	m.mu.Lock()
	defer m.mu.Unlock()
	pruneMediaTickets(m.mediaTickets, now)
	if len(m.mediaTickets) >= maxMobileStateItems {
		return "", time.Time{}, errors.New("当前活跃媒体票据过多，请稍后再试")
	}
	m.mediaTickets[ticket] = &mediaTicketEntry{
		User:      user,
		Scope:     scope,
		ExpiresAt: exp,
	}
	return ticket, exp, nil
}

func (m *mobileAuthState) validateMediaTicket(ticket string) (*store.User, string, bool) {
	now := time.Now().UTC()
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.mediaTickets[ticket]
	if !ok {
		return nil, "", false
	}
	if now.After(entry.ExpiresAt) {
		delete(m.mediaTickets, ticket)
		return nil, "", false
	}
	u := entry.User
	return &u, entry.Scope, true
}

func (m *mobileAuthState) createWebViewCode(entry *webviewCodeEntry) (string, error) {
	code, err := randomHexToken("wv_", 24)
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	m.mu.Lock()
	defer m.mu.Unlock()
	pruneWebviewCodes(m.webviewCodes, now)
	if len(m.webviewCodes) >= maxMobileStateItems {
		return "", errors.New("当前活跃免登票据过多，请稍后再试")
	}
	m.webviewCodes[code] = entry
	return code, nil
}

func (m *mobileAuthState) consumeWebViewCode(code string) (*webviewCodeEntry, bool) {
	now := time.Now().UTC()
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.webviewCodes[code]
	if !ok {
		return nil, false
	}
	delete(m.webviewCodes, code)
	if now.After(entry.ExpiresAt) {
		return nil, false
	}
	return entry, true
}

func (s *Server) serverIdentity(ctx context.Context) (serverID, portalTitle string) {
	if s.deps.Store == nil {
		return "", ""
	}
	serverID, _ = s.deps.Store.EnsureServerID(ctx)
	title, ok, _ := s.deps.Store.GetSetting(ctx, "portal.title")
	if !ok || strings.TrimSpace(title) == "" {
		portalTitle = "明月云门户"
	} else {
		portalTitle = strings.TrimSpace(title)
	}
	return serverID, portalTitle
}

func isMediaTicketPath(path string) bool {
	if path == "/api/v1/files/raw" || path == "/api/v1/files/thumb" || path == "/api/v1/portal/wallpaper" {
		return true
	}
	if strings.HasPrefix(path, "/api/v1/anydrop/messages/") && strings.HasSuffix(path, "/raw") {
		return true
	}
	if strings.HasPrefix(path, "/api/v1/agents/attachments/") && strings.HasSuffix(path, "/raw") {
		return true
	}
	return false
}

func sanitizeRelativeNextPath(raw string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "/", nil
	}
	if !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") {
		return "", errors.New("跳转路径必须是以 / 开头的站内相对路径")
	}
	if strings.ContainsAny(p, "\\\r\n") || strings.Contains(p, "://") {
		return "", errors.New("跳转路径包含非法字符")
	}
	return p, nil
}

// Pairing links carry a one-time credential. Only an explicit operator
// setting can override the request origin behind a reverse proxy.
func pairingOrigin(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" ||
		strings.ContainsAny(u.Host, ",;") || strings.HasSuffix(u.Host, ":") {
		return nil
	}
	if port := u.Port(); port != "" {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return nil
		}
	}
	u.Path = ""
	return u
}

func buildPairCandidateURLs(host string, secure bool, lanIPs []string) []string {
	if public := pairingOrigin(strings.TrimSpace(os.Getenv("MINGYUE_PUBLIC_URL"))); public != nil {
		return []string{public.String()}
	}
	scheme := "http"
	if secure {
		scheme = "https"
	}
	port := "7070"
	urls := make([]string, 0, len(lanIPs)+1)
	seen := make(map[string]bool)
	add := func(addr string) {
		if !seen[addr] {
			urls = append(urls, addr)
			seen[addr] = true
		}
	}
	if u := pairingOrigin(scheme + "://" + host); u != nil {
		port = u.Port()
		name := u.Hostname()
		if !strings.EqualFold(name, "localhost") && !net.ParseIP(name).IsLoopback() {
			add(u.String())
		}
	}
	for _, ip := range lanIPs {
		addr := net.JoinHostPort(ip, port)
		if port == "" {
			addr = strings.TrimSuffix(addr, ":")
		}
		add(scheme + "://" + addr)
	}
	return urls
}

type DeviceLoginInput struct {
	Body struct {
		Username   string `json:"username" minLength:"1"`
		Password   string `json:"password" minLength:"1"`
		DeviceName string `json:"device_name" minLength:"1" maxLength:"64"`
		Scope      string `json:"scope,omitempty" required:"false" default:"full" enum:"full,readonly,anydrop"`
		ExpireDays int    `json:"expire_days,omitempty" required:"false" default:"0" minimum:"0" maximum:"3650"`
	}
}

type DeviceAuthOutput struct {
	Body struct {
		User        *store.User    `json:"user"`
		Token       store.APIToken `json:"token"`
		RawToken    string         `json:"raw_token"`
		ServerID    string         `json:"server_id"`
		PortalTitle string         `json:"portal_title"`
	}
}

type PairCodeCreateInput struct {
	host   string
	secure bool
	Body   struct {
		Scope      string `json:"scope,omitempty" required:"false" default:"full" enum:"full,readonly,anydrop"`
		ExpireDays int    `json:"expire_days,omitempty" required:"false" default:"0" minimum:"0" maximum:"3650"`
	}
}

// Host is a dedicated net/http request field, not a normal header.
func (in *PairCodeCreateInput) Resolve(ctx huma.Context) []error {
	in.host = ctx.Host()
	in.secure = ctx.TLS() != nil
	return nil
}

type PairCodeOutput struct {
	Body struct {
		Code        string   `json:"code"`
		ExpiresAt   string   `json:"expires_at"`
		ServerID    string   `json:"server_id"`
		PortalTitle string   `json:"portal_title"`
		LANIPs      []string `json:"lan_ips"`
		URLs        []string `json:"urls"`
		PairURI     string   `json:"pair_uri"`
	}
}

type PairExchangeInput struct {
	Body struct {
		Code       string `json:"code" minLength:"8" maxLength:"128"`
		DeviceName string `json:"device_name" minLength:"1" maxLength:"64"`
	}
}

type MediaTicketInput struct {
	Body struct {
		TTLSeconds int `json:"ttl_seconds,omitempty" required:"false" default:"300" minimum:"60" maximum:"600"`
	}
}

type MediaTicketOutput struct {
	Body struct {
		Ticket    string `json:"ticket"`
		ExpiresAt string `json:"expires_at"`
	}
}

type WebViewSessionInput struct {
	Body struct {
		Next string `json:"next,omitempty" required:"false" default:"/" maxLength:"256"`
	}
}

type WebViewSessionOutput struct {
	Body struct {
		Code      string `json:"code"`
		EnterURL  string `json:"enter_url"`
		ExpiresAt string `json:"expires_at"`
	}
}

func (s *Server) registerMobileAuthRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deviceLogin",
		Method:      http.MethodPost,
		Path:        "/api/v1/auth/device-login",
		Summary:     "移动端设备账号密码登录（签发绑定设备名的 PAT）",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, in *DeviceLoginInput) (*DeviceAuthOutput, error) {
		start := time.Now()
		user, err := s.deps.Store.Authenticate(ctx, in.Body.Username, in.Body.Password)
		if errors.Is(err, store.ErrNotInitialized) {
			return nil, huma.Error412PreconditionFailed("系统尚未初始化，请先完成设置向导")
		}
		if errors.Is(err, store.ErrInvalidCredentials) {
			s.recordWebAudit(in.Body.Username, "auth", "auth.device_login", "denied", "invalid credentials", start)
			return nil, huma.Error401Unauthorized("用户名或密码错误")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("登录验证失败")
		}

		scope := strings.TrimSpace(in.Body.Scope)
		if scope == "" {
			scope = "full"
		}
		res, err := s.deps.Store.CreateAPIToken(ctx, user.ID, in.Body.DeviceName, scope, in.Body.ExpireDays)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}

		serverID, portalTitle := s.serverIdentity(ctx)
		s.recordWebAudit(user.Username, "auth", "auth.device_login", "success", "device="+in.Body.DeviceName+" scope="+scope, start)

		out := &DeviceAuthOutput{}
		out.Body.User = user
		out.Body.Token = res.Token
		out.Body.RawToken = res.RawToken
		out.Body.ServerID = serverID
		out.Body.PortalTitle = portalTitle
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createPairCode",
		Method:      http.MethodPost,
		Path:        "/api/v1/auth/pair-codes",
		Summary:     "生成 120 秒一次性扫码配对码与配对 URI（仅限浏览器会话）",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, in *PairCodeCreateInput) (*PairCodeOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if tokenScopeFromContext(ctx) != "" {
			return nil, huma.Error403Forbidden("请使用浏览器会话生成配对二维码")
		}
		if s.mobileAuth == nil {
			return nil, huma.Error500InternalServerError("移动端配对模块未初始化")
		}

		start := time.Now()
		scope := strings.TrimSpace(in.Body.Scope)
		if scope == "" {
			scope = "full"
		}
		exp := time.Now().UTC().Add(pairCodeTTL)
		code, err := s.mobileAuth.createPairCode(&pairCodeEntry{
			UserID:     u.ID,
			Username:   u.Username,
			Scope:      scope,
			ExpireDays: in.Body.ExpireDays,
			ExpiresAt:  exp,
		})
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		lanIPs := detectLANIPv4s()
		urls := buildPairCandidateURLs(in.host, in.secure, lanIPs)
		serverID, portalTitle := s.serverIdentity(ctx)

		q := url.Values{}
		q.Set("code", code)
		if len(urls) > 0 {
			q.Set("urls", strings.Join(urls, ","))
		}
		if serverID != "" {
			q.Set("server_id", serverID)
		}
		if portalTitle != "" {
			q.Set("title", portalTitle)
		}
		pairURI := "mingyue://pair?" + q.Encode()

		s.recordWebAudit(u.Username, "auth", "auth.pair_code.create", "success", "scope="+scope, start)

		out := &PairCodeOutput{}
		out.Body.Code = code
		out.Body.ExpiresAt = exp.Format(time.RFC3339)
		out.Body.ServerID = serverID
		out.Body.PortalTitle = portalTitle
		out.Body.LANIPs = lanIPs
		out.Body.URLs = urls
		out.Body.PairURI = pairURI
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "exchangePairCode",
		Method:      http.MethodPost,
		Path:        "/api/v1/auth/pair-exchange",
		Summary:     "使用一次性配对码换取绑定设备名的个人访问令牌 (PAT)",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, in *PairExchangeInput) (*DeviceAuthOutput, error) {
		if s.mobileAuth == nil {
			return nil, huma.Error500InternalServerError("移动端配对模块未初始化")
		}
		start := time.Now()
		code := strings.TrimSpace(in.Body.Code)
		entry, ok := s.mobileAuth.consumePairCode(code)
		if !ok {
			s.recordWebAudit("anonymous", "auth", "auth.pair_exchange", "denied", "invalid or expired pair code", start)
			return nil, huma.Error401Unauthorized("配对码无效或已过期，请在网页端重新生成")
		}

		user, err := s.deps.Store.GetUserByID(ctx, entry.UserID)
		if err != nil {
			return nil, huma.Error401Unauthorized("配对码关联账号不存在")
		}

		res, err := s.deps.Store.CreateAPIToken(ctx, user.ID, in.Body.DeviceName, entry.Scope, entry.ExpireDays)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}

		serverID, portalTitle := s.serverIdentity(ctx)
		s.recordWebAudit(user.Username, "auth", "auth.pair_exchange", "success", "device="+in.Body.DeviceName+" scope="+entry.Scope, start)

		out := &DeviceAuthOutput{}
		out.Body.User = user
		out.Body.Token = res.Token
		out.Body.RawToken = res.RawToken
		out.Body.ServerID = serverID
		out.Body.PortalTitle = portalTitle
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createMediaTicket",
		Method:      http.MethodPost,
		Path:        "/api/v1/auth/media-ticket",
		Summary:     "签发短效只读媒体流票据（供播放器与图片视图通过 ?ticket= 访问）",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, in *MediaTicketInput) (*MediaTicketOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.mobileAuth == nil {
			return nil, huma.Error500InternalServerError("媒体票据模块未初始化")
		}
		ttlSeconds := in.Body.TTLSeconds
		if ttlSeconds == 0 {
			ttlSeconds = 300
		}
		ttl := time.Duration(ttlSeconds) * time.Second
		ticket, exp, err := s.mobileAuth.createMediaTicket(*u, tokenScopeFromContext(ctx), ttl)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}
		out := &MediaTicketOutput{}
		out.Body.Ticket = ticket
		out.Body.ExpiresAt = exp.Format(time.RFC3339)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createWebViewSession",
		Method:      http.MethodPost,
		Path:        "/api/v1/auth/webview-session",
		Summary:     "签发 30 秒一次性 WebView 免登跳转码",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, in *WebViewSessionInput) (*WebViewSessionOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if sc := tokenScopeFromContext(ctx); sc != "" && sc != "full" {
			return nil, huma.Error403Forbidden("仅完整权限令牌或浏览器会话可签发 WebView 免登票据")
		}
		nextPath, err := sanitizeRelativeNextPath(in.Body.Next)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		if s.mobileAuth == nil {
			return nil, huma.Error500InternalServerError("免登票据模块未初始化")
		}

		exp := time.Now().UTC().Add(webviewCodeTTL)
		code, err := s.mobileAuth.createWebViewCode(&webviewCodeEntry{
			UserID:    u.ID,
			Username:  u.Username,
			Next:      nextPath,
			ExpiresAt: exp,
		})
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}
		out := &WebViewSessionOutput{}
		out.Body.Code = code
		out.Body.EnterURL = "/api/v1/auth/webview-enter?code=" + code
		out.Body.ExpiresAt = exp.Format(time.RFC3339)
		return out, nil
	})
}

func (s *Server) handleWebViewEnter(w http.ResponseWriter, r *http.Request) {
	if s.mobileAuth == nil {
		writeJSONError(w, http.StatusInternalServerError, "免登票据模块未初始化")
		return
	}
	start := time.Now()
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	entry, ok := s.mobileAuth.consumeWebViewCode(code)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"title":"Unauthorized","status":401,"detail":"免登票据无效或已过期"}`))
		return
	}

	tok, exp, err := s.deps.Store.CreateSession(r.Context(), entry.UserID, r.UserAgent(), ratelimit.ClientIP(r), 24*time.Hour)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "创建免登会话失败")
		return
	}

	w.Header().Set("Set-Cookie", buildSessionCookie(tok, exp))
	w.Header().Set("Cache-Control", "no-store")
	s.recordWebAudit(entry.Username, "auth", "auth.webview_enter", "success", "next="+entry.Next, start)
	http.Redirect(w, r, entry.Next, http.StatusFound)
}
