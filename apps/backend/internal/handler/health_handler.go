package handler

import (
	"context"
	"net"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

// HealthHandler handles probes
type HealthHandler struct {
	db         *pgxpool.Pool
	redis      *redis.Client
	dockerHost string
	k8sReady   bool
	argoReady  bool
	aiURL      string
	vmURL      string
}

// NewHealthHandler creates handler
func NewHealthHandler(db *pgxpool.Pool, r *redis.Client, dockerHost string) *HealthHandler {
	return &HealthHandler{
		db:         db,
		redis:      r,
		dockerHost: dockerHost,
	}
}

// SetSubsystemChecks configures optional subsystem probes for /api/v1/monitoring/health.
func (h *HealthHandler) SetSubsystemChecks(k8sReady, argoReady bool, aiURL, vmURL string) {
	h.k8sReady = k8sReady
	h.argoReady = argoReady
	h.aiURL = strings.TrimRight(strings.TrimSpace(aiURL), "/")
	h.vmURL = strings.TrimRight(strings.TrimSpace(vmURL), "/")
}

// Liveness handles liveness check
func (h *HealthHandler) Liveness(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":    "ok",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// Readiness handles readiness check
func (h *HealthHandler) Readiness(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
	defer cancel()

	checks := make(map[string]string)
	allHealthy := true

	// check postgres database
	if h.db != nil {
		if err := h.db.Ping(ctx); err != nil {
			checks["database"] = "unhealthy: " + err.Error()
			allHealthy = false
		} else {
			checks["database"] = "connected"
		}
	} else {
		checks["database"] = "not_configured"
		allHealthy = false
	}

	// check redis cache
	if h.redis != nil {
		if err := h.redis.Ping(ctx).Err(); err != nil {
			checks["redis"] = "unhealthy: " + err.Error()
			allHealthy = false
		} else {
			checks["redis"] = "connected"
		}
	} else {
		checks["redis"] = "not_configured"
		allHealthy = false
	}

	// check docker daemon
	dockerStatus := h.checkDocker(ctx)
	checks["docker"] = dockerStatus
	if dockerStatus != "connected" {
		allHealthy = false
	}

	statusCode := http.StatusOK
	statusText := "ready"
	if !allHealthy {
		statusCode = http.StatusServiceUnavailable
		statusText = "unhealthy"
	}

	return c.JSON(statusCode, map[string]interface{}{
		"status":    statusText,
		"checks":    checks,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// SystemHealth returns detailed subsystem probe status for the monitoring dashboard.
func (h *HealthHandler) SystemHealth(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
	defer cancel()

	checks := make(map[string]string)
	if h.db != nil {
		if err := h.db.Ping(ctx); err != nil {
			checks["database"] = "unhealthy"
		} else {
			checks["database"] = "connected"
		}
	} else {
		checks["database"] = "not_configured"
	}

	if h.redis != nil {
		if err := h.redis.Ping(ctx).Err(); err != nil {
			checks["redis"] = "unhealthy"
		} else {
			checks["redis"] = "connected"
		}
	} else {
		checks["redis"] = "not_configured"
	}

	checks["docker"] = h.checkDocker(ctx)
	if h.k8sReady {
		checks["kubernetes"] = "connected"
	} else {
		checks["kubernetes"] = "unavailable"
	}
	if h.argoReady {
		checks["argocd"] = "connected"
	} else {
		checks["argocd"] = "unavailable"
	}
	checks["ai_service"] = checkHTTPHealth(ctx, h.aiURL, "/healthz")
	checks["victoriametrics"] = checkHTTPHealth(ctx, h.vmURL, "/health")

	overall := "healthy"
	for _, key := range []string{"database", "redis", "docker", "ai_service"} {
		if checks[key] != "connected" {
			overall = "degraded"
			break
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":    overall,
		"checks":    checks,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

func checkHTTPHealth(ctx context.Context, baseURL, path string) string {
	if baseURL == "" {
		return "not_configured"
	}
	target := baseURL
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		target = "http://" + target
	}
	client := &http.Client{Timeout: 2 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target+path, nil)
	if err != nil {
		return "invalid_url"
	}
	resp, err := client.Do(req)
	if err != nil {
		return "unreachable"
	}
	_ = resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return "connected"
	}
	return "unhealthy"
}

// checkDocker tests docker daemon
func (h *HealthHandler) checkDocker(ctx context.Context) string {
	if h.dockerHost != "" && !strings.HasPrefix(h.dockerHost, "unix://") {
		pingBase := strings.Replace(strings.TrimRight(h.dockerHost, "/"), "tcp://", "http://", 1)
		if !strings.HasPrefix(pingBase, "http://") && !strings.HasPrefix(pingBase, "https://") {
			pingBase = "http://" + pingBase
		}
		client := &http.Client{Timeout: 2 * time.Second}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, pingBase+"/_ping", nil)
		if err != nil {
			return "error: " + err.Error()
		}
		resp, err := client.Do(req)
		if err != nil {
			return "unreachable: " + err.Error()
		}
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			return "connected"
		}
		return "invalid_status"
	}

	// check local socket or pipe
	if runtime.GOOS == "windows" {
		if _, err := os.Stat(`\\.\pipe\docker_engine`); err == nil {
			return "connected"
		}
		// fallback to TCP 2375
		client := &http.Client{Timeout: 1 * time.Second}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost:2375/_ping", nil)
		if err == nil {
			if resp, err := client.Do(req); err == nil {
				_ = resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					return "connected"
				}
			}
		}
		return "pipe_not_found"
	}

	conn, err := net.DialTimeout("unix", "/var/run/docker.sock", 2*time.Second)
	if err != nil {
		return "socket_unreachable: " + err.Error()
	}
	_ = conn.Close()
	return "connected"
}
