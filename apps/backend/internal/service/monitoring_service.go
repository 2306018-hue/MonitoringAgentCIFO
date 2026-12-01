package service

import (
	"context"
	"log/slog"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/cifo-monitoring/backend/internal/integration"
	"github.com/cifo-monitoring/backend/internal/model"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// TimeSeriesPoint time-indexed data point
type TimeSeriesPoint struct {
	Timestamp string  `json:"timestamp"`
	Value     float64 `json:"value"`
	Secondary float64 `json:"secondary,omitempty"`
}

// MonitoringService aggregates cluster metrics
type MonitoringService interface {
	GetDashboardStats(ctx context.Context) (model.DashboardStats, error)
	GetCPUMetrics(ctx context.Context, timeRange string) ([]TimeSeriesPoint, error)
	GetMemoryMetrics(ctx context.Context, timeRange string) ([]TimeSeriesPoint, error)
	GetNetworkMetrics(ctx context.Context, timeRange string) ([]TimeSeriesPoint, error)
}

type monitoringServiceImpl struct {
	dockerService DockerService
	k8sService    KubernetesService
	vmClient      integration.VictoriaMetricsClient
	logger        *slog.Logger
	mu            sync.Mutex
	cpuHistory    []TimeSeriesPoint
	memHistory    []TimeSeriesPoint
	netHistory    []TimeSeriesPoint
}

// NewMonitoringService creates monitoring service
func NewMonitoringService(
	dockerService DockerService,
	k8sService KubernetesService,
	logger *slog.Logger,
) MonitoringService {
	return NewMonitoringServiceWithVM(dockerService, k8sService, nil, logger)
}

// NewMonitoringServiceWithVM creates monitoring service backed by VictoriaMetrics for historical queries.
func NewMonitoringServiceWithVM(
	dockerService DockerService,
	k8sService KubernetesService,
	vmClient integration.VictoriaMetricsClient,
	logger *slog.Logger,
) MonitoringService {
	return &monitoringServiceImpl{
		dockerService: dockerService,
		k8sService:    k8sService,
		vmClient:      vmClient,
		logger:        logger,
	}
}

func resolveTimeRange(timeRange string) (time.Duration, time.Duration, string) {
	switch strings.ToLower(strings.TrimSpace(timeRange)) {
	case "15m":
		return 15 * time.Minute, 1 * time.Minute, "15:04"
	case "6h":
		return 6 * time.Hour, 15 * time.Minute, "15:04"
	case "24h":
		return 24 * time.Hour, 1 * time.Hour, "15:04"
	case "7d":
		return 7 * 24 * time.Hour, 6 * time.Hour, "01/02 15h"
	default:
		return 1 * time.Hour, 5 * time.Minute, "15:04"
	}
}

func appendSample(buf []TimeSeriesPoint, pt TimeSeriesPoint) []TimeSeriesPoint {
	const maxSamples = 60
	buf = append(buf, pt)
	if len(buf) > maxSamples {
		buf = buf[len(buf)-maxSamples:]
	}
	out := make([]TimeSeriesPoint, len(buf))
	copy(out, buf)
	return out
}

// GetDashboardStats computes live KPI statistics
func (s *monitoringServiceImpl) GetDashboardStats(ctx context.Context) (model.DashboardStats, error) {
	ctxDocker, cancelDocker := context.WithTimeout(ctx, 3*time.Second)
	containers, _ := s.dockerService.ListContainers(ctxDocker, "")
	sys, _ := s.dockerService.GetSystemInfo(ctxDocker)
	cancelDocker()

	total := len(containers)
	running := 0
	stopped := 0
	incidentCount := 0

	for _, c := range containers {
		state := c.State
		if state == "running" {
			running++
		} else {
			stopped++
		}
		// check for anomalous state
		if state == "dead" || state == "restarting" {
			incidentCount++
		}
	}

	if sys.ContainersTotal > total {
		total = sys.ContainersTotal
		running = sys.ContainersRunning
		stopped = sys.ContainersStopped
	}

	// real host memory telemetry
	var totalRAM uint64
	if sys.TotalMemory > 0 {
		totalRAM = uint64(sys.TotalMemory)
	}
	var usedRAM uint64
	ramPercent := 0.0

	vmem, err := mem.VirtualMemoryWithContext(ctx)
	if err == nil && vmem != nil && vmem.Total > 0 {
		totalRAM = vmem.Total
		usedRAM = vmem.Used
		ramPercent = math.Round(vmem.UsedPercent*10) / 10
	} else {
		usedRAM = 0
		ramPercent = 0
	}

	// replicas count
	replicas := running

	// aggregate kubernetes workload telemetry
	if s.k8sService != nil {
		ctxK8s, cancelK8s := context.WithTimeout(ctx, 3*time.Second)
		if k8sPods, kErr := s.k8sService.ListPods(ctxK8s, ""); kErr == nil {
			for _, pod := range k8sPods {
				if pod.Status == "Running" {
					replicas++
				} else if pod.Status == "CrashLoopBackOff" || pod.Status == "Failed" || pod.Status == "Error" {
					incidentCount++
				}
			}
		}
		cancelK8s()
	}

	return model.DashboardStats{
		TotalContainers:   total,
		TotalReplicas:     replicas,
		OverallRAMPercent: ramPercent,
		UsedRAMBytes:      usedRAM,
		TotalRAMBytes:     totalRAM,
		ContainersOn:      running,
		ContainersOff:     stopped,
		ActiveIncidents:   incidentCount,
	}, nil
}

// GetCPUMetrics returns time-series CPU and RAM utilization from VictoriaMetrics or live host samples.
func (s *monitoringServiceImpl) GetCPUMetrics(ctx context.Context, timeRange string) ([]TimeSeriesPoint, error) {
	now := time.Now()
	if s.vmClient != nil {
		dur, step, tsFmt := resolveTimeRange(timeRange)
		start := now.Add(-dur)
		cpuSamples, err := s.vmClient.QueryRange(
			ctx,
			`100 - (avg(rate(node_cpu_seconds_total{mode="idle"}[2m])) * 100)`,
			start, now, step,
		)
		if err == nil && len(cpuSamples) > 0 {
			ramSamples, _ := s.vmClient.QueryRange(
				ctx,
				`(1 - (sum(node_memory_MemAvailable_bytes) / sum(node_memory_MemTotal_bytes))) * 100`,
				start, now, step,
			)
			ramByTS := make(map[int64]float64, len(ramSamples))
			for _, rs := range ramSamples {
				ramByTS[rs.Timestamp.Unix()] = math.Round(rs.Value*10) / 10
			}
			points := make([]TimeSeriesPoint, 0, len(cpuSamples))
			for _, cs := range cpuSamples {
				points = append(points, TimeSeriesPoint{
					Timestamp: cs.Timestamp.Format(tsFmt),
					Value:     math.Round(cs.Value*10) / 10,
					Secondary: ramByTS[cs.Timestamp.Unix()],
				})
			}
			return points, nil
		}
	}

	curCPU := 0.0
	if cpuPercents, err := cpu.PercentWithContext(ctx, 200*time.Millisecond, false); err == nil && len(cpuPercents) > 0 {
		curCPU = cpuPercents[0]
	}

	curRAM := 0.0
	if vmem, err := mem.VirtualMemoryWithContext(ctx); err == nil && vmem != nil {
		curRAM = vmem.UsedPercent
	}

	pt := TimeSeriesPoint{
		Timestamp: now.Format("15:04:05"),
		Value:     math.Round(curCPU*10) / 10,
		Secondary: math.Round(curRAM*10) / 10,
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.cpuHistory = appendSample(s.cpuHistory, pt)
	out := make([]TimeSeriesPoint, len(s.cpuHistory))
	copy(out, s.cpuHistory)
	return out, nil
}

// GetMemoryMetrics returns time-series memory utilization from VictoriaMetrics or live host samples.
func (s *monitoringServiceImpl) GetMemoryMetrics(ctx context.Context, timeRange string) ([]TimeSeriesPoint, error) {
	now := time.Now()
	if s.vmClient != nil {
		dur, step, tsFmt := resolveTimeRange(timeRange)
		start := now.Add(-dur)
		memPctSamples, err := s.vmClient.QueryRange(
			ctx,
			`(1 - (sum(node_memory_MemAvailable_bytes) / sum(node_memory_MemTotal_bytes))) * 100`,
			start, now, step,
		)
		if err == nil && len(memPctSamples) > 0 {
			usedSamples, _ := s.vmClient.QueryRange(
				ctx,
				`(sum(node_memory_MemTotal_bytes) - sum(node_memory_MemAvailable_bytes)) / (1024 * 1024 * 1024)`,
				start, now, step,
			)
			usedByTS := make(map[int64]float64, len(usedSamples))
			for _, us := range usedSamples {
				usedByTS[us.Timestamp.Unix()] = math.Round(us.Value*100) / 100
			}
			points := make([]TimeSeriesPoint, 0, len(memPctSamples))
			for _, ms := range memPctSamples {
				points = append(points, TimeSeriesPoint{
					Timestamp: ms.Timestamp.Format(tsFmt),
					Value:     math.Round(ms.Value*10) / 10,
					Secondary: usedByTS[ms.Timestamp.Unix()],
				})
			}
			return points, nil
		}
	}

	ramPercent := 0.0
	usedGB := 0.0
	if vmem, err := mem.VirtualMemoryWithContext(ctx); err == nil && vmem != nil {
		ramPercent = vmem.UsedPercent
		usedGB = float64(vmem.Used) / (1024 * 1024 * 1024)
	}

	pt := TimeSeriesPoint{
		Timestamp: now.Format("15:04:05"),
		Value:     math.Round(ramPercent*10) / 10,
		Secondary: math.Round(usedGB*100) / 100,
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.memHistory = appendSample(s.memHistory, pt)
	out := make([]TimeSeriesPoint, len(s.memHistory))
	copy(out, s.memHistory)
	return out, nil
}

// GetNetworkMetrics returns time-series network I/O throughput from VictoriaMetrics or live host counters.
func (s *monitoringServiceImpl) GetNetworkMetrics(ctx context.Context, timeRange string) ([]TimeSeriesPoint, error) {
	now := time.Now()
	if s.vmClient != nil {
		dur, step, tsFmt := resolveTimeRange(timeRange)
		start := now.Add(-dur)
		rxSamples, err := s.vmClient.QueryRange(
			ctx,
			`sum(rate(node_network_receive_bytes_total{device!="lo"}[2m])) / (1024 * 1024)`,
			start, now, step,
		)
		if err == nil && len(rxSamples) > 0 {
			txSamples, _ := s.vmClient.QueryRange(
				ctx,
				`sum(rate(node_network_transmit_bytes_total{device!="lo"}[2m])) / (1024 * 1024)`,
				start, now, step,
			)
			txByTS := make(map[int64]float64, len(txSamples))
			for _, ts := range txSamples {
				txByTS[ts.Timestamp.Unix()] = math.Round(ts.Value*100) / 100
			}
			points := make([]TimeSeriesPoint, 0, len(rxSamples))
			for _, rs := range rxSamples {
				points = append(points, TimeSeriesPoint{
					Timestamp: rs.Timestamp.Format(tsFmt),
					Value:     math.Round(rs.Value*100) / 100,
					Secondary: txByTS[rs.Timestamp.Unix()],
				})
			}
			return points, nil
		}
	}

	rxMB := 0.0
	txMB := 0.0
	netStats1, err1 := net.IOCountersWithContext(ctx, false)
	time.Sleep(100 * time.Millisecond)
	netStats2, err2 := net.IOCountersWithContext(ctx, false)

	if err1 == nil && err2 == nil && len(netStats1) > 0 && len(netStats2) > 0 {
		var rxDelta, txDelta uint64
		if netStats2[0].BytesRecv >= netStats1[0].BytesRecv {
			rxDelta = netStats2[0].BytesRecv - netStats1[0].BytesRecv
		}
		if netStats2[0].BytesSent >= netStats1[0].BytesSent {
			txDelta = netStats2[0].BytesSent - netStats1[0].BytesSent
		}
		rxMB = (float64(rxDelta) * 10.0) / (1024.0 * 1024.0)
		txMB = (float64(txDelta) * 10.0) / (1024.0 * 1024.0)
	}

	pt := TimeSeriesPoint{
		Timestamp: now.Format("15:04:05"),
		Value:     math.Round(rxMB*100) / 100,
		Secondary: math.Round(txMB*100) / 100,
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.netHistory = appendSample(s.netHistory, pt)
	out := make([]TimeSeriesPoint, len(s.netHistory))
	copy(out, s.netHistory)
	return out, nil
}
