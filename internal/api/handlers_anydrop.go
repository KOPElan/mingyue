package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/KOPElan/mingyue/internal/service/anydrop"
	"github.com/KOPElan/mingyue/internal/store"
)

type AnydropTopicsOutput struct {
	Body struct {
		StorageDir string               `json:"storage_dir"`
		Topics     []store.AnydropTopic `json:"topics"`
	}
}

type AnydropCreateTopicInput struct {
	Body store.AnydropTopicInput
}

type AnydropUpdateTopicInput struct {
	ID   int64 `path:"id"`
	Body store.AnydropTopicInput
}

type AnydropTopicSingleOutput struct {
	Body store.AnydropTopic
}

type AnydropDeleteTopicInput struct {
	ID          int64 `path:"id"`
	DeleteFiles bool  `query:"delete_files" default:"true"`
}

type AnydropListInput struct {
	ThroughID  int64  `query:"through_id" minimum:"1" required:"false" doc:"返回截至该消息 ID（含）的消息窗口"`
	TopicID    int64  `query:"topic_id" default:"0" doc:"按主题 ID 筛选（0 表示全部主题）"`
	Kind       string `query:"kind" default:"all" doc:"消息类型筛选: all | text | link | image | video | file"`
	Query      string `query:"q" doc:"全文搜索关键词"`
	PinnedOnly bool   `query:"pinned" doc:"仅看置顶收藏"`
	DateFrom   string `query:"date_from" required:"false" doc:"起始时间 (RFC3339)"`
	DateTo     string `query:"date_to" required:"false" doc:"截止时间 (RFC3339)"`
	Limit      int    `query:"limit" default:"200" minimum:"1" maximum:"500"`
}

type AnydropListOutput struct {
	Body struct {
		StorageDir string                 `json:"storage_dir"`
		Messages   []store.AnydropMessage `json:"messages"`
	}
}

type AnydropSendTextInput struct {
	UserAgent string `header:"User-Agent"`
	Body      struct {
		TopicID int64  `json:"topic_id,omitempty"`
		Content string `json:"content" minLength:"1" maxLength:"16384"`
	}
}

type AnydropSingleOutput struct {
	Body store.AnydropMessage
}

type AnydropReferencesInput struct {
	UserAgent string `header:"User-Agent"`
	Body      struct {
		TopicID int64    `json:"topic_id" minimum:"1"`
		Paths   []string `json:"paths" minItems:"1" maxItems:"64"`
	}
}

type AnydropReferencesOutput struct {
	Body struct {
		Messages []store.AnydropMessage `json:"messages"`
	}
}

// Anydrop-only tokens and their media tickets grant no file-manager access.
func canReadAnydropReferences(ctx context.Context) bool {
	scope := tokenScopeFromContext(ctx)
	return scope == "" || patScopeAllows(scope, http.MethodGet, "/api/v1/files/raw")
}

type AnydropPinInput struct {
	ID   int64 `path:"id"`
	Body struct {
		Pinned bool `json:"pinned"`
	}
}

type AnydropDeleteInput struct {
	ID         int64 `path:"id"`
	DeleteFile bool  `query:"delete_file" default:"true"`
}

type AnydropBatchDeleteInput struct {
	Body struct {
		IDs         []int64 `json:"ids" minItems:"1"`
		DeleteFiles bool    `json:"delete_files"`
	}
}

type AnydropBatchDeleteOutput struct {
	Body struct {
		Deleted int `json:"deleted"`
	}
}

func (s *Server) registerAnydropRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listAnydropTopics",
		Method:      http.MethodGet,
		Path:        "/api/v1/anydrop/topics",
		Summary:     "列出所有 Anydrop 聊天主题（含最新消息摘要与消息计数）",
		Tags:        []string{"Anydrop"},
	}, func(ctx context.Context, _ *struct{}) (*AnydropTopicsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		topics, err := s.deps.Store.ListAnydropTopics(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取 Anydrop 主题列表失败")
		}
		out := &AnydropTopicsOutput{}
		out.Body.StorageDir = s.deps.AnydropService.StorageDir()
		out.Body.Topics = topics
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createAnydropTopic",
		Method:      http.MethodPost,
		Path:        "/api/v1/anydrop/topics",
		Summary:     "创建新的 Anydrop 聊天主题（如：日常、工作、素材）",
		Tags:        []string{"Anydrop"},
	}, func(ctx context.Context, in *AnydropCreateTopicInput) (*AnydropTopicSingleOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		tp, err := s.deps.Store.CreateAnydropTopic(ctx, in.Body)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &AnydropTopicSingleOutput{Body: *tp}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "updateAnydropTopic",
		Method:      http.MethodPut,
		Path:        "/api/v1/anydrop/topics/{id}",
		Summary:     "重命名、修改说明或归档/取消归档 Anydrop 主题",
		Tags:        []string{"Anydrop"},
	}, func(ctx context.Context, in *AnydropUpdateTopicInput) (*AnydropTopicSingleOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		tp, err := s.deps.Store.UpdateAnydropTopic(ctx, in.ID, in.Body)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("主题不存在")
		}
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &AnydropTopicSingleOutput{Body: *tp}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteAnydropTopic",
		Method:      http.MethodDelete,
		Path:        "/api/v1/anydrop/topics/{id}",
		Summary:     "删除非默认主题及其包含的消息与附件",
		Tags:        []string{"Anydrop"},
	}, func(ctx context.Context, in *AnydropDeleteTopicInput) (*SimpleOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		err := s.deps.AnydropService.DeleteTopic(ctx, in.ID, in.DeleteFiles)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("主题不存在")
		}
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "clearAnydropTopicMessages",
		Method:      http.MethodDelete,
		Path:        "/api/v1/anydrop/topics/{id}/messages",
		Summary:     "清空指定主题下的全部历史消息与附件（保留主题本身）",
		Tags:        []string{"Anydrop"},
	}, func(ctx context.Context, in *AnydropDeleteTopicInput) (*AnydropBatchDeleteOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		deleted, err := s.deps.AnydropService.ClearTopicMessages(ctx, in.ID, in.DeleteFiles)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("主题不存在")
		}
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &AnydropBatchDeleteOutput{}
		out.Body.Deleted = int(deleted)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listAnydropMessages",
		Method:      http.MethodGet,
		Path:        "/api/v1/anydrop/messages",
		Summary:     "按主题获取 Anydrop 聊天消息流（支持分类、置顶、关键词与日期范围检索）",
		Tags:        []string{"Anydrop"},
	}, func(ctx context.Context, in *AnydropListInput) (*AnydropListOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		msgs, err := s.deps.Store.ListAnydropMessagesFiltered(ctx, store.AnydropQueryOptions{
			ThroughID:  in.ThroughID,
			TopicID:    in.TopicID,
			Kind:       in.Kind,
			Query:      in.Query,
			PinnedOnly: in.PinnedOnly,
			DateFrom:   in.DateFrom,
			DateTo:     in.DateTo,
			Limit:      in.Limit,
		})
		if err != nil {
			return nil, huma.Error500InternalServerError("读取 Anydrop 消息失败")
		}
		out := &AnydropListOutput{}
		out.Body.StorageDir = s.deps.AnydropService.StorageDir()
		out.Body.Messages = msgs
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "sendAnydropMessage",
		Method:      http.MethodPost,
		Path:        "/api/v1/anydrop/messages",
		Summary:     "向指定主题发送文字或超链接（自动解析链接卡片并 SSE 广播多端）",
		Tags:        []string{"Anydrop"},
	}, func(ctx context.Context, in *AnydropSendTextInput) (*AnydropSingleOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		msg, err := s.deps.AnydropService.SendText(ctx, in.Body.TopicID, in.Body.Content, in.UserAgent)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &AnydropSingleOutput{Body: *msg}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID:  "sendAnydropReferences",
		Method:       http.MethodPost,
		Path:         "/api/v1/anydrop/references",
		Summary:      "发送服务器文件实时引用，删除消息不会删除源文件",
		Tags:         []string{"Anydrop"},
		MaxBodyBytes: 512 << 10,
	}, func(ctx context.Context, in *AnydropReferencesInput) (*AnydropReferencesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if !canReadAnydropReferences(ctx) {
			return nil, huma.Error403Forbidden("无权引用服务器文件")
		}
		messages, err := s.deps.AnydropService.SendReferences(ctx, in.Body.TopicID, in.Body.Paths, in.UserAgent)
		switch {
		case errors.Is(err, store.ErrNotFound):
			return nil, huma.Error404NotFound("目标主题不存在")
		case errors.Is(err, anydrop.ErrInvalidReference):
			return nil, huma.Error422UnprocessableEntity(err.Error())
		case err != nil:
			return nil, huma.Error500InternalServerError("发送文件引用失败")
		}
		out := &AnydropReferencesOutput{}
		out.Body.Messages = messages
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "pinAnydropMessage",
		Method:      http.MethodPut,
		Path:        "/api/v1/anydrop/messages/{id}/pin",
		Summary:     "置顶或取消置顶 Anydrop 消息",
		Tags:        []string{"Anydrop"},
	}, func(ctx context.Context, in *AnydropPinInput) (*AnydropSingleOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		msg, err := s.deps.Store.SetAnydropPinned(ctx, in.ID, in.Body.Pinned)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("消息不存在")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("操作失败")
		}
		return &AnydropSingleOutput{Body: *msg}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteAnydropMessage",
		Method:      http.MethodDelete,
		Path:        "/api/v1/anydrop/messages/{id}",
		Summary:     "删除单条 Anydrop 记录（可选同步清理本地附件文件）",
		Tags:        []string{"Anydrop"},
	}, func(ctx context.Context, in *AnydropDeleteInput) (*SimpleOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		err := s.deps.AnydropService.Delete(ctx, in.ID, in.DeleteFile)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("消息不存在")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("删除失败")
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "batchDeleteAnydropMessages",
		Method:      http.MethodPost,
		Path:        "/api/v1/anydrop/messages/batch/delete",
		Summary:     "批量删除选中的多条 Anydrop 消息（支持多选模式）",
		Tags:        []string{"Anydrop"},
	}, func(ctx context.Context, in *AnydropBatchDeleteInput) (*AnydropBatchDeleteOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		cnt := s.deps.AnydropService.BatchDelete(ctx, in.Body.IDs, in.Body.DeleteFiles)
		out := &AnydropBatchDeleteOutput{}
		out.Body.Deleted = cnt
		return out, nil
	})
}

// handleAnydropUpload streams uploaded attachments into ~/Anydrop/YYYY-MM/ inside topic_id and pushes SSE events.
func (s *Server) handleAnydropUpload(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	topicID := int64(1)
	if rawTopic := r.URL.Query().Get("topic_id"); rawTopic != "" {
		if parsed, err := strconv.ParseInt(rawTopic, 10, 64); err == nil && parsed > 0 {
			topicID = parsed
		}
	}

	mr, err := r.MultipartReader()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "无效的 multipart 上传请求: "+err.Error())
		return
	}

	caption := r.URL.Query().Get("caption")
	created := make([]*store.AnydropMessage, 0)
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "上传流中断: "+err.Error())
			return
		}
		if part.FileName() == "" {
			if part.FormName() == "caption" {
				b, _ := io.ReadAll(io.LimitReader(part, 4096))
				caption = string(b)
			}
			_ = part.Close()
			continue
		}
		msg, upErr := s.deps.AnydropService.UploadStream(r.Context(), topicID, part.FileName(), caption, r.UserAgent(), part)
		_ = part.Close()
		if upErr != nil {
			writeJSONError(w, http.StatusBadRequest, "保存快传附件失败: "+upErr.Error())
			return
		}
		created = append(created, msg)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"messages": created,
		"count":    len(created),
	})
}

// handleAnydropRaw streams an Anydrop attachment via http.ServeContent (Range streaming supported).
func (s *Server) handleAnydropRaw(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "无效的消息 ID")
		return
	}
	msg, err := s.deps.Store.GetAnydropMessage(r.Context(), id)
	if err != nil || (!msg.IsReference && msg.FilePath == "") {
		writeJSONError(w, http.StatusNotFound, "附件记录不存在")
		return
	}

	if msg.IsReference {
		w.Header().Set("Cache-Control", "private, no-store")
		if !canReadAnydropReferences(r.Context()) {
			writeJSONError(w, http.StatusForbidden, "无权访问服务器文件")
			return
		}
		f, _, err := s.deps.FileManager.OpenReference(r.Context(), msg.ReferencePath)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "引用的服务器文件已移动、删除或无法读取")
			return
		}
		defer f.Close()
		// No stale 304 responses for live files replaced within the same second.
		w.Header().Set("Content-Type", "application/octet-stream")
		serveUserFile(w, r, filepath.Base(msg.ReferencePath), true, f, time.Time{})
		return
	}

	f, err := os.Open(msg.FilePath)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "附件物理文件已被移动或删除")
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		writeJSONError(w, http.StatusNotFound, "无法读取附件")
		return
	}
	name := msg.FileName
	if name == "" {
		name = filepath.Base(msg.FilePath)
	}
	serveUserFile(w, r, name, r.URL.Query().Get("download") == "1", f, info.ModTime())
}
