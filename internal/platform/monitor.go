package platform

import (
	"context"
	"math"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	gnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/sensors"
)

// SystemSnapshot is the unified real-time telemetry payload served by REST and SSE.
type SystemSnapshot struct {
	Timestamp        string  `json:"timestamp"`
	Hostname         string  `json:"hostname"`
	OS               string  `json:"os"`
	Platform         string  `json:"platform"`
	KernelVersion    string  `json:"kernel_version"`
	Arch             string  `json:"arch"`
	UptimeSec        uint64  `json:"uptime_sec"`
	CPUPercent       float64 `json:"cpu_percent"`
	CPUCores         int     `json:"cpu_cores"`
	Load1            float64 `json:"load1"`
	Load5            float64 `json:"load5"`
	Load15           float64 `json:"load15"`
	MemTotal         uint64  `json:"mem_total"`
	MemUsed          uint64  `json:"mem_used"`
	MemPercent       float64 `json:"mem_percent"`
	SwapTotal        uint64  `json:"swap_total"`
	SwapUsed         uint64  `json:"swap_used"`
	SwapPercent      float64 `json:"swap_percent"`
	DiskMount        string  `json:"disk_mount"`
	DiskTotal        uint64  `json:"disk_total"`
	DiskUsed         uint64  `json:"disk_used"`
	DiskPercent          float64 `json:"disk_percent"`
	DiskReadBytesPerSec  float64 `json:"disk_read_bytes_per_sec"`
	DiskWriteBytesPerSec float64 `json:"disk_write_bytes_per_sec"`
	TempCelsius          float64 `json:"temp_celsius"`
	TempSensor           string  `json:"temp_sensor,omitempty"`
	NetRxBytesPerSec     float64 `json:"net_rx_bytes_per_sec"`
	NetTxBytesPerSec float64 `json:"net_tx_bytes_per_sec"`
	NetRxTotal       uint64  `json:"net_rx_total"`
	NetTxTotal       uint64  `json:"net_tx_total"`
}

// MetricPoint is a compact telemetry sample stored in Monitor's in-memory trend buffer.
type MetricPoint struct {
	Timestamp   string  `json:"timestamp"`
	CPUPercent  float64 `json:"cpu_percent"`
	MemPercent  float64 `json:"mem_percent"`
	DiskPercent float64 `json:"disk_percent"`
	NetRx       float64 `json:"net_rx"`
	NetTx       float64 `json:"net_tx"`
}

const maxHistoryPoints = 60

// Monitor collects host resource metrics and computes live network throughput deltas.
type Monitor struct {
	mu         sync.Mutex
	lastSample time.Time
	lastRx         uint64
	lastTx         uint64
	hasLastNet     bool
	lastDiskRead   uint64
	lastDiskWrite  uint64
	lastDiskTime   time.Time
	hasLastDiskIO  bool
	history        []MetricPoint
}

// History returns a copy of the most recent telemetry points (oldest first).
func (m *Monitor) History() []MetricPoint {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]MetricPoint, len(m.history))
	copy(out, m.history)
	return out
}

// NewMonitor initializes a cross-platform system resource monitor.
func NewMonitor() *Monitor {
	return &Monitor{}
}

// isVirtualIface reports whether a NIC is loopback or a virtual/container interface.
func isVirtualIface(name string) bool {
	n := strings.ToLower(name)
	if n == "lo" || strings.HasPrefix(n, "loopback") {
		return true
	}
	for _, p := range []string{"docker", "veth", "br-", "virbr", "cni", "flannel", "cali", "podman", "lxc", "lxd", "tun", "tap", "vmnet", "vboxnet"} {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
}

// Collect gathers a fresh SystemSnapshot.
func (m *Monitor) Collect(ctx context.Context) SystemSnapshot {
	now := time.Now().UTC()
	snap := SystemSnapshot{
		Timestamp: now.Format(time.RFC3339),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		CPUCores:  runtime.NumCPU(),
	}

	if hi, err := host.InfoWithContext(ctx); err == nil && hi != nil {
		snap.Hostname = hi.Hostname
		if hi.Platform != "" {
			snap.Platform = hi.Platform + " " + hi.PlatformVersion
		} else {
			snap.Platform = hi.OS
		}
		snap.KernelVersion = hi.KernelVersion
		snap.UptimeSec = hi.Uptime
	}

	if pcts, err := cpu.PercentWithContext(ctx, 0, false); err == nil && len(pcts) > 0 {
		snap.CPUPercent = round1(pcts[0])
	}
	if cnt, err := cpu.CountsWithContext(ctx, true); err == nil && cnt > 0 {
		snap.CPUCores = cnt
	}

	if avg, err := load.AvgWithContext(ctx); err == nil && avg != nil {
		snap.Load1 = round2(avg.Load1)
		snap.Load5 = round2(avg.Load5)
		snap.Load15 = round2(avg.Load15)
	}

	if vm, err := mem.VirtualMemoryWithContext(ctx); err == nil && vm != nil {
		snap.MemTotal = vm.Total
		snap.MemUsed = vm.Used
		snap.MemPercent = round1(vm.UsedPercent)
	}
	if sw, err := mem.SwapMemoryWithContext(ctx); err == nil && sw != nil {
		snap.SwapTotal = sw.Total
		snap.SwapUsed = sw.Used
		snap.SwapPercent = round1(sw.UsedPercent)
	}

	mountPath := "/"
	if runtime.GOOS == "windows" {
		mountPath = "C:\\"
	}
	snap.DiskMount = mountPath
	if du, err := disk.UsageWithContext(ctx, mountPath); err == nil && du != nil {
		snap.DiskTotal = du.Total
		snap.DiskUsed = du.Used
		snap.DiskPercent = round1(du.UsedPercent)
	}

	if dios, err := disk.IOCountersWithContext(ctx); err == nil && len(dios) > 0 {
		var rBytes, wBytes uint64
		for _, d := range dios {
			rBytes += d.ReadBytes
			wBytes += d.WriteBytes
		}
		m.mu.Lock()
		if m.hasLastDiskIO {
			dt := now.Sub(m.lastDiskTime).Seconds()
			if dt >= 0.2 {
				if rBytes >= m.lastDiskRead {
					snap.DiskReadBytesPerSec = math.Round(float64(rBytes-m.lastDiskRead) / dt)
				}
				if wBytes >= m.lastDiskWrite {
					snap.DiskWriteBytesPerSec = math.Round(float64(wBytes-m.lastDiskWrite) / dt)
				}
			}
		}
		m.lastDiskRead = rBytes
		m.lastDiskWrite = wBytes
		m.lastDiskTime = now
		m.hasLastDiskIO = true
		m.mu.Unlock()
	}

	if temps, err := sensors.TemperaturesWithContext(ctx); err == nil && len(temps) > 0 {
		var bestTemp float64
		var bestKey string
		for _, t := range temps {
			if t.Temperature <= 0 || t.Temperature > 150 || math.IsNaN(t.Temperature) {
				continue
			}
			k := strings.ToLower(t.SensorKey)
			isCPU := strings.Contains(k, "core") || strings.Contains(k, "package") || strings.Contains(k, "tctl") || strings.Contains(k, "cpu")
			if bestTemp == 0 || (isCPU && !strings.Contains(strings.ToLower(bestKey), "cpu")) || t.Temperature > bestTemp {
				if isCPU || bestTemp == 0 || t.Temperature > bestTemp {
					bestTemp = t.Temperature
					bestKey = t.SensorKey
				}
			}
		}
		if bestTemp > 0 {
			snap.TempCelsius = round1(bestTemp)
			snap.TempSensor = bestKey
		}
	}

	if counters, err := gnet.IOCountersWithContext(ctx, true); err == nil && len(counters) > 0 {
		// Sum physical NICs only: the aggregate counter includes loopback and
		// virtual bridges (docker/veth), which count every byte as both rx and tx.
		var rx, tx uint64
		for _, c := range counters {
			if isVirtualIface(c.Name) {
				continue
			}
			rx += c.BytesRecv
			tx += c.BytesSent
		}
		snap.NetRxTotal = rx
		snap.NetTxTotal = tx

		m.mu.Lock()
		if m.hasLastNet {
			dt := now.Sub(m.lastSample).Seconds()
			if dt >= 0.2 {
				if rx >= m.lastRx {
					snap.NetRxBytesPerSec = math.Round(float64(rx-m.lastRx) / dt)
				}
				if tx >= m.lastTx {
					snap.NetTxBytesPerSec = math.Round(float64(tx-m.lastTx) / dt)
				}
			}
		}
		m.lastRx = rx
		m.lastTx = tx
		m.lastSample = now
		m.hasLastNet = true
		m.mu.Unlock()
	}

	m.mu.Lock()
	m.history = append(m.history, MetricPoint{
		Timestamp:   snap.Timestamp,
		CPUPercent:  snap.CPUPercent,
		MemPercent:  snap.MemPercent,
		DiskPercent: snap.DiskPercent,
		NetRx:       snap.NetRxBytesPerSec,
		NetTx:       snap.NetTxBytesPerSec,
	})
	if len(m.history) > maxHistoryPoints {
		m.history = m.history[len(m.history)-maxHistoryPoints:]
	}
	m.mu.Unlock()

	return snap
}

func round1(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*10) / 10
}

func round2(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*100) / 100
}
