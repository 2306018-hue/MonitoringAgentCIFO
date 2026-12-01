# CIFO Enterprise Monitoring & AI Ops Platform

Enterprise infrastructure monitoring platform for **ArgoCD (Kubernetes)** and **Docker**, featuring an autonomous multi-model AIOps assistant (Gemini, OpenAI, Claude, Ollama) and Telegram incident alerting.

## Technology Stack

- **Frontend**: Next.js 16 (App Router, React 19, TypeScript), Tailwind CSS, Zustand, TanStack Query v5, Apache ECharts v5, WebSocket.
- **Backend**: Go 1.25 (Echo v4, pgxpool, go-redis, slog, Prometheus, WebSocket).
- **AI Service**: Python 3.12 (FastAPI, Multi-Model Orchestrator & Circuit Breaker, Zero-Trust Human-in-the-Loop Tools).
- **Databases & Observability**: PostgreSQL 16, Redis 7, VictoriaMetrics, Grafana Loki, Promtail, Grafana Tempo, Prometheus, Alertmanager, Grafana.
- **DevOps**: Docker, K3d (local K8s), ArgoCD, Helm, Kustomize, GitHub Actions.

## Directory Structure

```text
/apps
  /frontend          # Next.js web dashboard (port 3001)
  /backend           # Go 1.25 core API & worker (port 8080)
  /ai-service        # Python 3.12 FastAPI AIOps agent (port 8000)
/packages
  /api-contracts     # OpenAPI 3.1 specification (openapi.yaml)
/infrastructure
  /local-testbed     # Docker Compose, Prometheus, Loki/Promtail, Keycloak, K3d, ArgoCD
  /kubernetes        # Helm chart (cifo-platform) & Kustomize base/overlays
  /security          # NetworkPolicies, RBAC, and Vault policies
/docs                # Architecture Decision Records, runbooks, guides, & SQL audits
/tests
  /load              # K6 performance tests
/scripts             # Bootstrap, build, test, & operational scripts
/sisa                # Archived unused, stub, and legacy phase-verification files
```

## Quickstart

1. **Install Prerequisites**:
   - Docker & Docker Compose
   - Go 1.25+
   - Node.js 22+
   - Python 3.12+
   - K3d & kubectl

2. **Start Infrastructure**:
   ```bash
   make dev-infra
   ```

3. **Run Services**:
   ```bash
   make dev-backend   # Port 8080
   make dev-frontend  # Port 3001
   make dev-ai        # Port 8000
   ```
