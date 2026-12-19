package platform

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"os/exec"
	"os/user"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	gnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

// ProcessInfo represents a lightweight snapshot of a running OS process.
type ProcessInfo struct {
	PID        int32   `json:"pid"`
	Name       string  `json:"name"`
	Username   string  `json:"username"`
	CPUPercent float64 `json:"cpu_percent"`
	MemPercent float32 `json:"mem_percent"`
	MemRSS     uint64  `json:"mem_rss"`
	Status     string  `json:"status"`
	Cmdline    string  `json:"cmdline"`
	OwnProcess bool    `json:"own_process"`
}

// SystemdServiceInfo represents one Linux systemd .service unit.
type SystemdServiceInfo struct {
	Unit          string `json:"unit"`
	LoadState     string `json:"load_state"`
	ActiveState   string `json:"active_state"`
	SubState      string `json:"sub_state"`
	UnitFileState string `json:"unit_file_state"`
	Description   string `json:"description"`
	Protected     bool   `json:"protected"`
}

// NetworkInterfaceInfo summarizes one host network interface and its counters.
type NetworkInterfaceInfo struct {
	Name         string   `json:"name"`
	MTU          int      `json:"mtu"`
	HardwareAddr string   `json:"hardware_addr"`
	Flags        []string `json:"flags"`
	IsUp         bool     `json:"is_up"`
	IsLoopback   bool     `json:"is_loopback"`
	IPv4         []string `json:"ipv4"`
	IPv6         []string `json:"ipv6"`
	BytesSent    uint64   `json:"bytes_sent"`
	BytesRecv    uint64   `json:"bytes_recv"`
	PacketsSent  uint64   `json:"packets_sent"`
	PacketsRecv  uint64   `json:"packets_recv"`
}

// ListeningPortInfo summarizes one listening TCP/UDP socket on the host.
type ListeningPortInfo struct {
	Protocol    string `json:"protocol"`
	LocalAddr   string `json:"local_addr"`
	Port        uint32 `json:"port"`
	State       string `json:"state"`
	PID         int32  `json:"pid"`
	ProcessName string `json:"process_name"`
}

// ListProcesses returns up to 250 running processes sorted by CPU and RSS descending.
func ListProcesses(ctx context.Context) ([]ProcessInfo, error) {
	procs, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return nil, err
	}

	curUser := ""
	if u, err := user.Current(); err == nil && u != nil {
		curUser = u.Username
	}
	selfPID := int32(os.Getpid())

	list := make([]ProcessInfo, 0, len(procs))
	for _, p := range procs {
		name, err := p.NameWithContext(ctx)
		if err != nil || name == "" {
			continue
		}
		uname, _ := p.UsernameWithContext(ctx)
		cpuPct, _ := p.CPUPercentWithContext(ctx)
		if math.IsNaN(cpuPct) || math.IsInf(cpuPct, 0) || cpuPct < 0 {
			cpuPct = 0
		}
		memPct, _ := p.MemoryPercentWithContext(ctx)
		if math.IsNaN(float64(memPct)) || math.IsInf(float64(memPct), 0) || memPct < 0 {
			memPct = 0
		}
		var rss uint64
		if memInfo, err := p.MemoryInfoWithContext(ctx); err == nil && memInfo != nil {
			rss = memInfo.RSS
		}
		status := ""
		if statuses, err := p.StatusWithContext(ctx); err == nil && len(statuses) > 0 {
			status = statuses[0]
		}
		cmdline, _ := p.CmdlineWithContext(ctx)
		if len(cmdline) > 240 {
			cmdline = cmdline[:240] + "…"
		}

		own := curUser != "" && uname != "" && sameOSUsername(curUser, uname) && p.Pid != selfPID && p.Pid > 1
		list = append(list, ProcessInfo{
			PID:        p.Pid,
			Name:       name,
			Username:   uname,
			CPUPercent: math.Round(cpuPct*10) / 10,
			MemPercent: float32(math.Round(float64(memPct)*10) / 10),
			MemRSS:     rss,
			Status:     status,
			Cmdline:    cmdline,
			OwnProcess: own,
		})
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].CPUPercent != list[j].CPUPercent {
			return list[i].CPUPercent > list[j].CPUPercent
		}
		if list[i].MemRSS != list[j].MemRSS {
			return list[i].MemRSS > list[j].MemRSS
		}
		return list[i].PID < list[j].PID
	})

	if len(list) > 250 {
		list = list[:250]
	}
	return list, nil
}

func sameOSUsername(a, b string) bool {
	if strings.EqualFold(a, b) {
		return true
	}
	// On Windows user.Current() may be DOMAIN\user while process username may omit DOMAIN.
	if idx := strings.LastIndex(a, `\`); idx >= 0 {
		a = a[idx+1:]
	}
	if idx := strings.LastIndex(b, `\`); idx >= 0 {
		b = b[idx+1:]
	}
	return strings.EqualFold(a, b)
}

// IsOwnProcess checks whether pid belongs to the current OS user (and is not PID <= 1 or self).
func IsOwnProcess(ctx context.Context, pid int) bool {
	if pid <= 1 || pid == os.Getpid() {
		return false
	}
	u, err := user.Current()
	if err != nil || u == nil {
		return false
	}
	p, err := process.NewProcessWithContext(ctx, int32(pid))
	if err != nil {
		return false
	}
	uname, err := p.UsernameWithContext(ctx)
	if err != nil || uname == "" {
		return false
	}
	return sameOSUsername(u.Username, uname)
}

// SignalOwnProcess sends TERM or KILL directly to a process owned by the current OS user.
func SignalOwnProcess(pid int, sigName string) error {
	if pid <= 1 || pid == os.Getpid() {
		return errors.New("禁止对系统核心进程或服务自身发送终止信号")
	}
	s := strings.ToUpper(strings.TrimPrefix(strings.TrimSpace(sigName), "SIG"))
	if s == "" {
		s = "TERM"
	}
	return signalLocalProcess(pid, s)
}

var protectedSystemdUnits = map[string]bool{
	"mingyue.service":        true,
	"mingyue-helper.service": true,
	"mingyue-helper.socket":  true,
}

// ListSystemdServices enumerates Linux systemd .service units (unprivileged read-only).
func ListSystemdServices(ctx context.Context) ([]SystemdServiceInfo, bool, error) {
	if runtime.GOOS != "linux" {
		return []SystemdServiceInfo{}, false, nil
	}
	if _, err := exec.LookPath("systemctl"); err != nil {
		return []SystemdServiceInfo{}, false, nil
	}

	cctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	unitFiles := make(map[string]string)
	if out, err := exec.CommandContext(cctx, "systemctl", "list-unit-files", "--type=service", "--no-pager", "--plain", "--no-legend").Output(); err == nil {
		scanner := bufio.NewScanner(bytes.NewReader(out))
		for scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			if len(fields) >= 2 && strings.HasSuffix(fields[0], ".service") {
				// Skip template units like getty@.service from direct action list unless instantiated.
				if strings.Contains(fields[0], "@.service") {
					continue
				}
				unitFiles[fields[0]] = fields[1]
			}
		}
	}

	byUnit := make(map[string]SystemdServiceInfo)
	if out, err := exec.CommandContext(cctx, "systemctl", "list-units", "--type=service", "--all", "--no-pager", "--plain", "--no-legend").Output(); err == nil {
		scanner := bufio.NewScanner(bytes.NewReader(out))
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			// Fields: UNIT LOAD ACTIVE SUB DESCRIPTION...
			fields := strings.Fields(line)
			if len(fields) < 4 || !strings.HasSuffix(fields[0], ".service") {
				continue
			}
			unit := fields[0]
			desc := ""
			if len(fields) > 4 {
				desc = strings.Join(fields[4:], " ")
			}
			byUnit[unit] = SystemdServiceInfo{
				Unit:          unit,
				LoadState:     fields[1],
				ActiveState:   fields[2],
				SubState:      fields[3],
				UnitFileState: unitFiles[unit],
				Description:   desc,
				Protected:     protectedSystemdUnits[strings.ToLower(unit)],
			}
		}
	}

	// Include installed unit files that aren't currently loaded in memory.
	for unit, ufState := range unitFiles {
		if _, exists := byUnit[unit]; !exists {
			byUnit[unit] = SystemdServiceInfo{
				Unit:          unit,
				LoadState:     "not-loaded",
				ActiveState:   "inactive",
				SubState:      "dead",
				UnitFileState: ufState,
				Description:   "",
				Protected:     protectedSystemdUnits[strings.ToLower(unit)],
			}
		}
	}

	res := make([]SystemdServiceInfo, 0, len(byUnit))
	for _, item := range byUnit {
		res = append(res, item)
	}

	stateRank := func(st string) int {
		switch st {
		case "failed":
			return 0
		case "active":
			return 1
		case "activating", "deactivating":
			return 2
		default:
			return 3
		}
	}
	sort.Slice(res, func(i, j int) bool {
		ri, rj := stateRank(res[i].ActiveState), stateRank(res[j].ActiveState)
		if ri != rj {
			return ri < rj
		}
		return res[i].Unit < res[j].Unit
	})
	return res, true, nil
}

// ReadServiceLogsLocal attempts an unprivileged `journalctl` read for a systemd unit.
func ReadServiceLogsLocal(ctx context.Context, unit string, lines int) (string, error) {
	if runtime.GOOS != "linux" {
		return "", errors.New("仅 Linux 宿主机支持 journalctl 日志读取")
	}
	if _, err := exec.LookPath("journalctl"); err != nil {
		return "", errors.New("宿主机未找到 journalctl")
	}
	if lines <= 0 {
		lines = 120
	}
	if lines > 500 {
		lines = 500
	}
	cctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, "journalctl", "-u", unit, "-n", strconv.Itoa(lines), "--no-pager", "-o", "short-iso").CombinedOutput()
	text := string(out)
	if err != nil {
		return text, err
	}
	return text, nil
}

// GetNetworkOverview collects host interfaces, byte/packet counters, and listening TCP/UDP ports.
func GetNetworkOverview(ctx context.Context) ([]NetworkInterfaceInfo, []ListeningPortInfo, error) {
	ifaces, err := gnet.InterfacesWithContext(ctx)
	if err != nil {
		return []NetworkInterfaceInfo{}, []ListeningPortInfo{}, err
	}

	ioMap := make(map[string]gnet.IOCountersStat)
	if counters, err := gnet.IOCountersWithContext(ctx, true); err == nil {
		for _, c := range counters {
			ioMap[c.Name] = c
		}
	}

	netIfaces := make([]NetworkInterfaceInfo, 0, len(ifaces))
	for _, ifa := range ifaces {
		var ipv4, ipv6 []string
		for _, addr := range ifa.Addrs {
			ipStr := addr.Addr
			host := ipStr
			if idx := strings.Index(ipStr, "/"); idx >= 0 {
				host = ipStr[:idx]
			}
			parsed := net.ParseIP(host)
			if parsed == nil {
				continue
			}
			if parsed.To4() != nil {
				ipv4 = append(ipv4, ipStr)
			} else {
				ipv6 = append(ipv6, ipStr)
			}
		}
		if ipv4 == nil {
			ipv4 = []string{}
		}
		if ipv6 == nil {
			ipv6 = []string{}
		}
		isUp := false
		isLoop := false
		for _, f := range ifa.Flags {
			lf := strings.ToLower(f)
			if lf == "up" {
				isUp = true
			}
			if lf == "loopback" {
				isLoop = true
			}
		}
		io := ioMap[ifa.Name]
		flags := ifa.Flags
		if flags == nil {
			flags = []string{}
		}
		netIfaces = append(netIfaces, NetworkInterfaceInfo{
			Name:         ifa.Name,
			MTU:          ifa.MTU,
			HardwareAddr: ifa.HardwareAddr,
			Flags:        flags,
			IsUp:         isUp,
			IsLoopback:   isLoop,
			IPv4:         ipv4,
			IPv6:         ipv6,
			BytesSent:    io.BytesSent,
			BytesRecv:    io.BytesRecv,
			PacketsSent:  io.PacketsSent,
			PacketsRecv:  io.PacketsRecv,
		})
	}

	sort.Slice(netIfaces, func(i, j int) bool {
		if netIfaces[i].IsLoopback != netIfaces[j].IsLoopback {
			return !netIfaces[i].IsLoopback
		}
		if netIfaces[i].IsUp != netIfaces[j].IsUp {
			return netIfaces[i].IsUp
		}
		return netIfaces[i].Name < netIfaces[j].Name
	})

	ports := collectListeningPorts(ctx)
	return netIfaces, ports, nil
}

var ssProcRe = regexp.MustCompile(`"([^"]+)",pid=(\d+)`)

func collectListeningPorts(ctx context.Context) []ListeningPortInfo {
	if runtime.GOOS == "linux" {
		if _, err := exec.LookPath("ss"); err == nil {
			if ports := parseSSListening(ctx); len(ports) > 0 {
				return ports
			}
		}
	}
	return collectListeningPortsGopsutil(ctx)
}

func parseSSListening(ctx context.Context) []ListeningPortInfo {
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, "ss", "-tulnpH").Output()
	if err != nil {
		return nil
	}
	var ports []ListeningPortInfo
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 5 {
			continue
		}
		proto := strings.ToLower(fields[0])
		state := fields[1]
		local := fields[4]
		addr, portNum := splitHostPortLoose(local)
		if portNum == 0 {
			continue
		}
		if strings.Contains(addr, ":") && (proto == "tcp" || proto == "udp") {
			proto += "6"
		}
		var pid int32
		procName := ""
		if len(fields) >= 7 {
			rest := strings.Join(fields[6:], " ")
			if m := ssProcRe.FindStringSubmatch(rest); len(m) == 3 {
				procName = m[1]
				if p, err := strconv.Atoi(m[2]); err == nil {
					pid = int32(p)
				}
			}
		}
		ports = append(ports, ListeningPortInfo{
			Protocol:    proto,
			LocalAddr:   addr,
			Port:        portNum,
			State:       state,
			PID:         pid,
			ProcessName: procName,
		})
	}
	sortListeningPorts(ports)
	return ports
}

func splitHostPortLoose(raw string) (string, uint32) {
	idx := strings.LastIndex(raw, ":")
	if idx < 0 {
		return raw, 0
	}
	host := strings.Trim(raw[:idx], "[]")
	p, err := strconv.ParseUint(raw[idx+1:], 10, 32)
	if err != nil {
		return host, 0
	}
	return host, uint32(p)
}

func collectListeningPortsGopsutil(ctx context.Context) []ListeningPortInfo {
	conns, err := gnet.ConnectionsWithContext(ctx, "inet")
	if err != nil {
		return []ListeningPortInfo{}
	}
	procNames := make(map[int32]string)
	lookupProc := func(pid int32) string {
		if pid <= 0 {
			return ""
		}
		if n, ok := procNames[pid]; ok {
			return n
		}
		name := ""
		if p, err := process.NewProcessWithContext(ctx, pid); err == nil {
			name, _ = p.NameWithContext(ctx)
		}
		procNames[pid] = name
		return name
	}

	seen := make(map[string]bool)
	ports := make([]ListeningPortInfo, 0, 32)
	for _, c := range conns {
		isTCP := c.Type == 1
		isUDP := c.Type == 2
		if isTCP && c.Status != "LISTEN" {
			continue
		}
		if !isTCP && !isUDP {
			continue
		}
		if c.Laddr.Port == 0 {
			continue
		}
		proto := "tcp"
		state := c.Status
		if isUDP {
			proto = "udp"
			state = "UNCONN"
		}
		if c.Family == 10 || c.Family == 23 || strings.Contains(c.Laddr.IP, ":") {
			proto += "6"
		}
		key := fmt.Sprintf("%s|%s|%d|%d", proto, c.Laddr.IP, c.Laddr.Port, c.Pid)
		if seen[key] {
			continue
		}
		seen[key] = true
		ports = append(ports, ListeningPortInfo{
			Protocol:    proto,
			LocalAddr:   c.Laddr.IP,
			Port:        c.Laddr.Port,
			State:       state,
			PID:         c.Pid,
			ProcessName: lookupProc(c.Pid),
		})
	}
	sortListeningPorts(ports)
	return ports
}

func sortListeningPorts(ports []ListeningPortInfo) {
	sort.Slice(ports, func(i, j int) bool {
		if ports[i].Port != ports[j].Port {
			return ports[i].Port < ports[j].Port
		}
		if ports[i].Protocol != ports[j].Protocol {
			return ports[i].Protocol < ports[j].Protocol
		}
		return ports[i].LocalAddr < ports[j].LocalAddr
	})
}
