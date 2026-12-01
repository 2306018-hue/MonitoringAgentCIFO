# Audit Menyeluruh Kode Project CIFO & Rencana Perbaikan

Dokumen ini merangkum hasil analisis mendalam seluruh berkas pada repository **CIFO Enterprise Monitoring & AIOps Platform** (`apps/backend`, `apps/ai-service`, `apps/frontend`, `infrastructure/`, `packages/`, `scripts/`, dan `.github/`), termasuk daftar fitur yang masih **dummy/hardcoded/halusinasi**, **ketidakcocokan kontrak (contract mismatch)**, **bug runtime & build**, **celah keamanan**, serta **rencana perbaikan terstruktur**.

---

## 1. Fitur Dummy, Hardcoded, & "Halusinasi" (Tidak Terhubung ke Sistem Nyata)

### 1.1 Frontend (`apps/frontend`)

| Komponen / File | Lokasi | Kondisi Saat Ini (Dummy / Terputus) |
|---|---|---|
| **Global Search Bar** | `src/components/layout/header.tsx` (L36, L115–128) | `searchQuery` hanya state lokal; tidak ada listener `Ctrl+K` dan tidak mencari cluster/insiden ke backend. |
| **Time Range Selector** | `src/components/layout/header.tsx` (L37, L46–52, L134–164) | `timeRange` (`Last 15 Minutes` .. `Last 7 Days`) hanya state lokal di Header; tidak pernah diteruskan ke `MonitoringPage` atau `HostResourceUsage`. |
| **Quick Fix: Redis Cache** | `src/components/layout/header.tsx` (L86–92, L396–410) | 100% palsu — tidak memanggil endpoint backend apa pun, hanya memicu notifikasi lokal `"Redis transient session keys validated and refreshed"`. |
| **Quick Fix: Exited Containers** | `src/components/layout/header.tsx` (L69–78) | Mengirim `?status=exited`, namun backend hanya mengenali `running` dan `stopped`, sehingga seluruh kontainer dikembalikan dan `exited.data[0]` (berpotensi kontainer sehat) ikut di-restart. |
| **Quick Fix: ArgoCD Sync** | `src/components/layout/header.tsx` (L62–63, L381) | Meng-hardcode nama aplikasi `"cifo-monitoring-agent"` (dan tidak mengirim `dry_run`). |
| **Notification Store Seed** | `src/store/notification-store.ts` (L22–51) | Setiap awal load selalu mengisi 3 notifikasi palsu (`"CPU Load Spike"`, `"Connection Timeout"` pada `'payment-gateway'`, `"Docker Sync Completed"` 145 kontainer) + `unreadCount: 2`. |
| **Architecture Status Widget** | `src/components/widgets/architecture-status.tsx` (L80–99, L110–120, L155–174) | Kartu *Prober Daemon*, *Docker Daemon*, dan *Model AI Engine* memakai teks status statis (`"State: HEALTHY • K3d Klaster OK"`, `"Engine Ready"`, `"Online • Autonomous Level 2"`) tanpa mengecek status layanan sebenarnya. |
| **Host Resource Usage Fallback & Tab AI Tokens** | `src/components/widgets/host-resource-usage.tsx` (L60–67, L77–84, L320–328) | Jika titik data kosong, grafik jatuh ke array sintetis (`cpu: 20, 35, 28, 42`); tab *AI Tokens* membaca `prompt_tokens`, `completion_tokens`, `total_calls`, `active_model` yang tidak dikirim backend → tampil `0` dan teks fallback `"Gemini 2.0 Flash / OpenAI"`. |
| **Label Statis Dashboard & K8s** | `(dashboard)/layout.tsx` (L53–64), `monitoring/page.tsx` (L44), `argocd-status-widget.tsx` (L91), `kubernetes/page.tsx` (L295) | Menampilkan teks statis `"Telemetry: Active"`, `"AIOps Engine v2.0"`, `"K3d & Docker Swarm"`, `"Sync Engine: Active on K3d"`, dan `"100% Ready Status"` (walau node `NotReady` / `0`). |
| **Kubernetes Namespace Pills** | `src/app/(dashboard)/kubernetes/page.tsx` (L347–359) | Daftar namespace di-hardcode `["all", "default", "argocd", "kube-system"]`, tidak diambil dinamis dari cluster. |
| **Settings: Field Tidak Tersimpan** | `src/app/(dashboard)/settings/page.tsx` (L61–64, L79–90, L471–509, L638–922) | Field `retention_days`, `refresh_interval`, `ai_auto_remediation`, `ai_analysis_threshold`, `email_enabled`, `email_recipients`, `critical/warning/info/auto_resolve_alert`, dan `quiet_hours_*` tidak ada di skema DB (`migrations/008` & `006`) maupun struct Go (`model/settings.go`), sehingga terbuang saat disimpan. |
| **Settings: Banner AI & Active Sessions** | `src/app/(dashboard)/settings/page.tsx` (L103–132, L349–352, L838–853, L1282–1342) | Banner status AI/Ollama di-hardcode `"ACTIVE"` tanpa health check; tab *Security & Sessions* mengarang sesi dari `navigator.userAgent` + `ip: "127.0.0.1"`, dan *Revoke* hanya memodifikasi state lokal. |
| **AI Assistant Widget Prompt Gitea** | `src/components/widgets/ai-assistant-widget.tsx` (L195, L293) | Menampilkan tombol/ajakan `"Deploy Gitea"` padahal backend & AI service tidak memiliki tool/integrasi Gitea. |

### 1.2 Backend Go (`apps/backend`)

| Komponen / File | Lokasi | Kondisi Saat Ini (Dummy / Stub / Terputus) |
|---|---|---|
| **Synthetic Time-Series Monitoring** | `internal/service/monitoring_service.go` (L93–100, L133–244) | `GetCPUMetrics`, `GetMemoryMetrics`, dan `GetNetworkMetrics` mengabaikan `timeRange`, hanya mengambil 1 sampel sesaat via `gopsutil` lalu mengarang 7 titik historis ke belakang via aritmetika modulo (serta fallback `25%` RAM / `15%` CPU / `0.05 MB/s`). |
| **VictoriaMetrics / Prometheus / Loki** | Seluruh `apps/backend` | Tidak ada client Go yang melakukan query ke VictoriaMetrics (`:8428`), Prometheus (`:9090`), maupun Loki (`:3100`). |
| **Prometheus HTTP Middleware** | `internal/handler/metrics_handler.go` (L17, L90–114), `cmd/server/main.go` (L173, L210) | `Metrics.Middleware()` (`http_requests_total`, `http_request_duration_seconds`) dan gauge `activeWebsocketConns` dibuat tetapi tidak pernah didaftarkan ke Echo router atau WS Hub. |
| **AI Read-Only Tools Stub** | `internal/service/ai_service.go` (L400–448) | `get_argocd_app_status` hardcoded selalu mengembalikan `"Synced & Healthy"`. 4 tool (`get_deployment_info`, `get_node_resources`, `get_docker_stats`, `get_argocd_history`) masuk `default` dan hanya mengembalikan `"Tool '...' executed successfully"`. `get_pod_status` & `list_docker_containers` membuang detail objek & mengabaikan filter; jika service `nil`/error, mengembalikan string seolah sukses. Hasil tool read-only juga tidak pernah dikirim balik ke LLM. |
| **AI Write Tools Error Ignored** | `internal/service/ai_service.go` (L451–496) | 5 write tool (`restart_deployment`, `scale_deployment`, `restart_container`, `stop_container`, `sync_argocd_app`) membuang seluruh error (`_ = ...`) dan selalu melaporkan sukses meski service `nil` atau gagal; IP di-hardcode `"127.0.0.1"` dan `actor` diisi `role`. |
| **Telegram & DB Settings Terputus** | `cmd/server/main.go` (L142), `internal/service/settings_service.go` (L361), `internal/integration/telegram_client.go` (L77–80) | `TelegramClient` hanya baca env/Vault saat startup (mengabaikan token/chat ID yang diubah lewat `/settings`). `TestTelegramNotification` mengabaikan error (`_ = ...`), dan `SendMessage` saat unconfigured mengembalikan `nil` sehingga `notifications` tetap mencatat `status = "sent"`. |
| **Email Notification Gateway** | Seluruh `apps/backend` | Belum ada konfigurasi SMTP, client, maupun pengirim email. |
| **Unused Configs & Placeholders** | `internal/config/config.go`, `internal/integration/integration.go`, `internal/service/service.go`, `internal/middleware/auth.go` (L77–91) | `ArgoCDURL`, `ArgoCDToken`, `VaultAddr`/`VaultToken` (pasca-startup) tidak dipakai; `integration.go`, `service.go`, dan `AuthStub` adalah placeholder mati. |
| **Worker Loop Ganda & Eskalasi Berulang** | `cmd/server/main.go` (L157–169), `cmd/worker/main.go` (L56–70), `internal/service/incident_service.go` (L336–351) | Loop ticker `CheckEscalations` & `ProcessRetryQueue` berjalan ganda di `server` dan `worker`. `CheckEscalations` tidak mencatat status sudah dieskalasi sehingga mengirim alert ulang setiap menit untuk insiden `open > 15m`. |

### 1.3 Layanan AI Python (`apps/ai-service`)

| Komponen / File | Lokasi | Kondisi Saat Ini (Dummy / Stub / Terputus) |
|---|---|---|
| **Tools Hanya Skema Deklaratif** | `app/tools/*.py` (`base.py`, `docker_tools.py`, `kubectl_tools.py`, `argocd_tools.py`) | 13 `ToolDefinition` hanya mendefinisikan JSON Schema untuk LLM function calling; tidak ada fungsi eksekusi di Python. `settings.backend_api_url` (`config/settings.py` L10) tidak pernah dipakai. |
| **Deterministic Mock Provider** | `app/providers/mock_provider.py`, `app/agent/orchestrator.py` (L45) | Aktif di semua environment sebagai fallback terakhir; membalas prompt dengan jawaban canned tentang `payment-gateway` / `cifo-payment-service` / `auth-service` jika provider lain tidak tersedia. |
| **gRPC & LangChain Tidak Terpakai** | `Dockerfile` (L34), `requirements.txt`, `pyproject.toml`, `config/settings.py` (L9) | Dependency `langchain*`, `grpcio*`, dan port `50051` terpasang, namun layanan hanya memakai `httpx` langsung dan HTTP FastAPI port `8000`. |
| **Memory & Summarization Tidak Dipakai** | `app/agent/memory.py` (L23, L50), `app/prompts/summarize_prompt.txt`, `app/main.py` (L104) | `session_memories` adalah `dict` global tanpa pembersihan (`is_expired()` dan `should_summarize()` tidak pernah dipanggil). |
| **Ollama Tanpa Tool Calling** | `app/providers/ollama_provider.py` (L24, L36–40, L56) | Argumen `tools` diabaikan dan selalu mengembalikan `tool_calls=[]`. |

---

## 2. Bug Kritis, Kontrak Antar Service yang Putus, & Error Build

### 2.1 Error Compile TypeScript di Frontend (`strict: true`)
1. `src/components/layout/header.tsx` (L63): `argocdService.syncApplication(..., { prune: false })` kekurangan properti wajib `dry_run` (`ArgoSyncRequest`).
2. `src/components/widgets/ai-assistant-widget.tsx` (L95, L109, L119–121, L144): Mengirim `model_preference` (tidak ada di `AIChatRequest`), membaca `response.content`, `input_tokens`, `output_tokens`, `estimated_cost_usd` (tidak ada di `AIChatResponse` tipe TS), dan memanggil `aiService.approveToolCall()` yang tidak ada (nama di service: `approveTool()`).
3. `src/components/widgets/architecture-status.tsx` (L44, L168): Membaca `aiUsage?.active_model`, `total_calls`, `prompt_tokens` yang tidak ada pada `AIUsageStats`.
4. `src/components/widgets/host-resource-usage.tsx` (L323, L326): Membaca `aiUsage?.prompt_tokens`, `completion_tokens`, `active_model`, `total_calls` yang tidak ada pada `AIUsageStats`.

### 2.2 Kontrak JSON Putus (Frontend ↔ Go Backend ↔ Python AI Service)

| Fitur / Endpoint | Frontend (`apps/frontend`) | Backend Go (`apps/backend`) | AI Service (`apps/ai-service`) | Dampak |
|---|---|---|---|---|
| **AI Tool Approve / Reject** | Kirim `toolCall.id` ke `/tools/:id/approve` (untuk Approve & Reject sekaligus) | Cari `ai_action_audit_log` pakai `approval_id`; endpoint terpisah `/approve` dan `/reject` | — | **Approve gagal 404** (ID salah); **Reject memanggil `/approve` sehingga mengeksekusi aksi write!** |
| **AI Chat Request** | `AIChatRequest` mengirim `{ model }` | `model.AIChatRequest` membaca `{ model_preference }` | `ChatRequest` membaca `{ provider, model }` | Pilihan model di `ChatContainer` diabaikan oleh Go. |
| **AI Chat Response** | Harap `{ reply, provider, model, latency_ms, cost_usd, pending_tool_call }` | Kirim `{ content, reply, model_used, provider_name, input_tokens, output_tokens, estimated_cost_usd }` | Kirim `{ content, model_used, provider_name, input_tokens, output_tokens, estimated_cost_usd }` | `latency_ms` & `cost_usd` di `ChatContainer` selalu `undefined`. |
| **AI Sessions & Messages** | `AISession` harap `provider, model, updated_at`; `AIMessage` harap `tool_calls` | `AISession` kirim `status, model_preference, last_activity_at`; `AIMessage` tanpa `tool_calls` | — | Metadata model/waktu di History kosong; kartu tool call hilang saat reload sesi. |
| **AI Models Fallback** | `ai-service.ts` fallback pakai display name (`"Gemini 2.0 Flash"`, `"Claude 3.5 Sonnet"`) sebagai `selectedModel` | Teruskan string tersebut ke Python | API Anthropic/Gemini menolak nama display atau unversioned | Pemilihan model fallback gagal saat dikirim ke provider asli. |
| **AI Usage Stats** | `settings/page.tsx` harap `total_sessions, total_messages`; widget harap `prompt_tokens, completion_tokens, total_calls, active_model` | Kirim `total_tokens, total_cost_usd, request_count, provider_breakdown, model_breakdown` | — | Statistik detail di widget & Settings selalu menampilkan `0`. |
| **Incident AI RCA** | `incidents/page.tsx` harap `root_cause, impact_analysis, recommended_actions[], prevention_steps[], confidence_score, generated_at` | `RCAResponse` hanya kirim `rca_summary, model_used, provider_name, estimated_cost_usd` | `DiagnoseResponse` hanya kirim `rca_summary` (dan `metrics` diabaikan) | Bagian detail terstruktur pada UI RCA kosong. |
| **Audit Logs (`SystemEventLogs`)** | Baca `created_at`, `username`, `resource`, `status === "failed"` | Kirim `timestamp`, `actor_id`, `resource_type`, `resource_id`, `result` | — | Waktu log selalu `[00:00:00]` dan pesan berisi `undefined`. |
| **Docker Filter `?status=exited`** | `header.tsx` kirim `exited` | `docker_service.go` hanya filter `running` & `stopped` | — | Filter `exited` mengembalikan semua kontainer. |
| **Format Error HTTP** | Beberapa komponen baca `err.response?.data?.message` | Kembalikan RFC 7807 `{ title, status, detail, instance }` | — | Pesan error detail dari backend tidak terbaca di UI. |

### 2.3 Bug Runtime & Logika Lainnya
- **Nil Pointer Panic di Backend Go (`cmd/server/main.go`, `ai_service.go`, `auth_service.go`, `ws/streamer.go`)**:
  - Jika `NewDockerClient`, `NewKubernetesClient`, atau `NewArgoCDClient` gagal saat startup, service tetap dibuat/nil dan rute tetap terdaftar → panic saat endpoint diakses.
  - `GenerateRCAForIncident` (`ai_service.go:350-355`) tidak mengecek `inc == nil` saat `incidentRepo.GetByID` mengembalikan `(nil, nil)` untuk ID yang tidak ada → panic.
  - `BlacklistToken` (`auth_service.go:176-186`) tidak mengecek `s.redis == nil`.
  - `ValidateToken` (`auth_service.go:86`) panic jika token persis `"dev-token-"` (string role kosong).
  - `listenDockerEvents` (`ws/streamer.go:289`) panic jika panjang `event.Actor.ID < 12`.
- **Kubernetes Log Terminal (`log-terminal.tsx:48-51, 154` & `kubernetes/page.tsx`)**:
  - `LogTerminal` hanya menyalin `initialLogs` saat `prev.length === 0`, sehingga tombol Refresh dan polling 5 detik tidak pernah memperbarui log.
  - Pencarian log memakai `new RegExp` tanpa escape karakter spesial regex (mengetik `[`, `(`, `*` langsung crash `SyntaxError`).
  - `kubernetes/page.tsx` memakai `key={pod.name}` / `d.name` / `svc.name` (collision jika `namespace === "all"`), dan `selectedContainer` tidak punya dropdown UI.
- **Keycloak SSO Login Tidak Bekerja (`use-auth.ts:14-32`, `login/page.tsx`, `cifo-realm.json:40-49`)**:
  - `loginWithKeycloak` memakai `response_type=token` (implicit flow), tetapi `login/page.tsx` tidak mem-parsing `#access_token` dari hash URL; realm Keycloak juga hanya mengizinkan `http://localhost:3000` sementara frontend berjalan di port `3001`.
- **Python `diagnose_endpoint` Rawan Crash (`apps/ai-service/app/main.py:288-293`)**:
  - Menggunakan `DIAGNOSIS_PROMPT.format(...)` — karakter `{` atau `}` pada `alert_name`/`resource` akan memicu `KeyError`/`ValueError` (HTTP 500).
  - `PromptSanitizer.detect_injection` tidak dijalankan pada `history` maupun `DiagnoseRequest.logs`.
- **Circuit Breaker Python (`app/agent/circuit_breaker.py:47-57`)**:
  - `window_seconds=60` lebih kecil dari `recovery_time_seconds=120`, sehingga kegagalan pertama di status `HALF_OPEN` tidak langsung membuka circuit kembali.
- **Sequential Failover Melebihi Timeout Go**:
  - Python `orchestrator.chat()` bisa menunggu `Google (5s) + OpenAI (6s) + Anthropic (30s) + Ollama (30s)`, melebihi timeout `HTTPAIClient` Go (`35s`).
- **Query SQL & Middleware Bugs**:
  - `GetMessagesBySession` (`ai_repository.go:179-185`) memakai `ORDER BY created_at ASC LIMIT $2` (mengambil 20 pesan **terawal**, bukan 20 pesan **terbaru**).
  - `Metrics.Middleware` dan `RequestLogger` memanggil `c.Error(err)` lalu `return nil`, sehingga `TracerMiddleware` di luarnya tidak pernah mencatat error pada span OTel.
  - `RateLimiter.applyLimit` (`ratelimit.go:85-118`) rawan tabrakan member ZSet (`UnixNano()`) dan menambahkan request 429 ke ZSet sebelum mengecek limit.
  - `SettingsRepository` (`settings_repository.go:50-65, 124-132`) mengembalikan `ID: ""` saat tabel kosong, menyebabkan `UPDATE ... WHERE id = $14` gagal sintaks UUID.
  - `CheckEscalations` (`incident_service.go:336-351`) tidak mencatat flag eskalasi; `ProcessAlertmanagerWebhook` menyatukan alert tanpa label resource (`resourceID == ""`).
  - `system_settings` / `notification_settings` di `seed-data.sql` (menambahkan `admin@cifo.id`) berbeda dengan user Keycloak (`@cifo.local`).

---

## 3. Celah Keamanan & Otorisasi (Security & RBAC Gaps)

1. **WebSocket Client Fallback ke `"dev-token-admin"` (`src/lib/ws-client.ts:32`)**: Jika belum login (termasuk di halaman `/login` karena `AppProvider` me-mount `NotificationToastProvider`), browser membuka koneksi WS memakai `"dev-token-admin"`.
2. **WebSocket Server Tanpa Origin Check & Topic RBAC (`websocket_handler.go:30-39`, `ws/client.go`)**: `CheckOrigin` selalu mengembalikan `true` (risiko CSWSH), token dikirim via URL `?token=`, dan `viewer` bisa subscribe ke `docker_logs:*` / `k8s_logs:*`.
3. **RBAC Database Tertimpa & `is_active` Diabaikan (`middleware/auth.go:53-62`, `auth_service.go:150-173`)**:
   - `RequireAuth` menjalankan `UpsertKeycloakUser` di setiap request yang menimpa `users.role` dengan role dari JWT (membatalkan perubahan role lewat halaman Settings Admin), tidak memeriksa `user.IsActive == false`, dan *fail-open* saat DB sync gagal.
   - `ValidateToken` tidak memvalidasi `iss` (`WithIssuer`) dan `aud` (`WithAudience`), serta dalam mode `development` mengizinkan kredensial hardcoded (`admin123`, `devops123`, `viewer123`).
4. **Missing Authorization / Ownership di AI & Incident**:
   - `ProcessChat` tidak mengecek `session.UserID == userID` (user lain bisa menyuntikkan pesan ke sesi milik user lain).
   - `RejectTool` tidak memeriksa role maupun `audit.UserID == userID` (siapa pun termasuk `viewer` bisa me-reject aksi pending milik orang lain).
   - `POST /api/v1/incidents/:id/rca` tidak dibatasi role (dapat dipicu oleh `viewer`).
   - `POST /api/v1/webhooks/alertmanager` terbuka tanpa autentikasi/token/signature.
5. **Validator Echo Tidak Pernah Dipanggil**: `e.Validator = validator.New()` dipasang di `main.go:97`, tetapi `c.Validate()` tidak pernah dipanggil di handler mana pun.
6. **UI Tidak Membatasi Akses Role `viewer`**: Tombol Quick Fix, ArgoCD Sync, Kubernetes Scale/Restart, form Settings, dan request Audit Logs tetap muncul/dipanggil untuk role `viewer` (memicu 403).
7. **Header Admin Fallback (`header.tsx:276-306`)**: Menampilkan `"Administrator"` / `"ADMIN"` ketika `user` masih `null`.

---

## 4. Build, Infrastruktur, Contracts, & Scripts Drift

- **Build & Versi**:
  - `go.work` (`go 1.27.0`), `apps/backend/go.mod` (`go 1.25.0`), `apps/backend/Dockerfile` (`golang:1.22-alpine`), dan `.github/workflows/ci.yml` (`go-version: '1.22'`) saling tidak sinkron.
  - `apps/frontend/Dockerfile` memakai `node:20-alpine` & `npm ci` yang gagal `edgesOut` / konflik `vitest` (`@types/node`), serta mengekspos port `3000` sementara `next dev` di `package.json` berjalan di port `3001`.
  - `turbo.json` masih memakai sintaks v1 (`"pipeline"`) sedangkan `package.json` memasang `turbo ^2.4.4` (membutuhkan `"tasks"`).
- **Scripts Hardcoded (`scripts/*.ps1`) & Makefile**:
  - 16+ skrip PowerShell meng-hardcode `d:\agent v2` dan path lokal user `C:\Users\rin2r\...`.
  - `Makefile` memanggil `apps/backend/cmd/migrator/main.go` (file tidak ada); `start-remote.ps1` menyebut `start-infra.bat` (tidak ada); `verify-services.ps1` meng-query tabel `roles` (tidak ada); `debug-k3d.ps1` mencari `k3d-cifo-dev-agent-0/1` padahal `cluster-config.yaml` memakai `agents: 0`.
- **Infrastructure Testbed (`infrastructure/local-testbed/`)**:
  - `alertmanager` & `grafana` dipisah di `docker-compose.monitoring.yml` sementara `prometheus.yml` sudah menargetkan `alertmanager:9093`.
  - `vault` di `docker-compose.yml` tidak me-mount volume `vault_data` dan berjalan di mode `-dev`.
  - Tidak ada log shipper (Promtail/Alloy) untuk mengisi `loki:3100`.
  - `prometheus.yml` hanya meng-scrape `prometheus`, `victoriametrics`, dan `cifo-backend`, sehingga 10+ rule di `alert-rules.yml` (cAdvisor, kube-state-metrics, node-exporter, blackbox, ai-service) tidak pernah punya data.
- **API Contracts (`packages/api-contracts/`)**:
  - `openapi.yaml` hanya memuat 7 endpoint (tertinggal ~35+ route) dengan skema error & payload yang berbeda dari backend.
  - `ai_service.proto` mendefinisikan gRPC yang tidak diimplementasikan; `.env.example` backend dan Helm `values.yaml` masih mengarah ke port gRPC `50051` padahal komunikasi menggunakan REST `:8000`.
- **Helm / Kustomize / CI (`infrastructure/kubernetes/`, `.github/workflows/`)**:
  - Subchart individual kosong (`Chart.yaml` saja); `cifo-platform` chart kekurangan secret PostgreSQL/Redis/Backend, DNS `AI_SERVICE_ADDR` salah key/port, `NEXT_PUBLIC_BACKEND_URL` memakai DNS internal cluster, dan `values-staging.yaml` set `replicaCount: 1` dengan `pdb.minAvailable: 1` (memblokir drain).
  - `kustomize/base` hanya berisi RBAC/NetworkPolicy tanpa workload Deployment/Service; workflow `ci.yml` & `deploy-*.yml` masih non-blocking dan merujuk app ArgoCD `cifo-staging`/`cifo-production` yang belum didefinisikan.

---

## 5. Rencana Perbaikan Bertahap (Roadmap)

### Paket 1 — Perbaikan Fondasi Build & Kontrak Inti (Prioritas Utama)
1. Perbaiki 4 file error TypeScript di `apps/frontend` (`header.tsx`, `ai-assistant-widget.tsx`, `architecture-status.tsx`, `host-resource-usage.tsx`) sehingga `next build` lulus tanpa `ignoreBuildErrors`.
2. Sinkronkan `Dockerfile` backend (`golang:1.25-alpine`), `Dockerfile` frontend (`node:22-alpine`, lockfile & port konsisten), `turbo.json` (`tasks`), dan `.env.example` (`AI_SERVICE_URL=http://127.0.0.1:8000`).
3. Perbaiki alur **AI Tool Approval & Reject** end-to-end (kirim `approval_id`, pisahkan pemanggilan `/approve` dan `/reject`, samakan status & response schema).
4. Samakan kontrak JSON untuk `AIChatRequest`/`Response`, `AISession`, `AIMessage`, `AIUsageStats`, `RCAResponse`, `AuditLog` (`SystemEventLogs`), `?status=exited/stopped`, serta parsing error `.detail` (RFC 7807).
5. Perbaiki `LogTerminal` (refresh `initialLogs`, escape regex pencarian) dan `kubernetes/page.tsx` (React keys unik per namespace + dropdown container).

### Paket 2 — Eliminasi Fitur Dummy / Halusinasi & Aktifkan Integrasi Nyata
1. Hapus seed notifikasi palsu di `notification-store.ts`, hapus Quick Fix Redis palsu, dan ganti prompt contoh `"Deploy Gitea"` di `AIAssistantWidget`.
2. Hubungkan `ArchitectureStatus` ke endpoint health check nyata dan hubungkan **Time Range Selector** di Header ke query monitoring.
3. Aktifkan `metrics.Middleware()` + gauge WS di `main.go`, serta sambungkan `MonitoringService` ke query historis nyata **VictoriaMetrics** (`/api/v1/query_range`) sebagai ganti titik sintetis modulo.
4. Implementasikan 4 AI read-only tools yang masih stub (`get_argocd_app_status`, `get_deployment_info`, `get_node_resources`, `get_docker_stats`, `get_argocd_history`), tambahkan loop agar output read-only tools dianalisis oleh LLM, dan tangani error pada `executeWriteTool`.
5. Hubungkan `TelegramClient` ke `notification_settings` di DB/Vault secara dinamis, kembalikan error asli pada `TestTelegramNotification`, dan selaraskan field form `/settings` dengan skema DB (atau tambah migrasi 010).

### Paket 3 — Keamanan, Auth/RBAC, & Stabilitas Backend
1. Hapus fallback `"dev-token-admin"` di `ws-client.ts`, perbaiki `CheckOrigin` WS, validasi token & topic RBAC WS, serta perbaiki SSO Keycloak OIDC (atau ganti ke Authorization Code + PKCE).
2. Perbaiki `RequireAuth`: jangan menimpa role DB di setiap request, wajib cek `user.IsActive`, dan fail-closed saat error DB; tambah `WithIssuer`/`WithAudience` pada validasi JWT.
3. Tambahkan pengecekan kepemilikan (`UserID`) pada `ProcessChat` & `RejectTool`, batasi role pada `POST /incidents/:id/rca`, aktifkan `c.Validate()` di handler, dan amankan webhook Alertmanager.
4. Tambahkan nil-guard di `main.go`, `GenerateRCAForIncident`, `BlacklistToken`, `ValidateToken`, dan `ws/streamer.go`; perbaiki urutan `GetMessagesBySession` (`DESC` lalu balik urutan), `RateLimiter`, serta deduplikasi eskalasi insiden.

### Paket 4 — Infrastruktur, Scripts, & Contracts
1. Hapus seluruh path hardcoded `d:\agent v2` / `C:\Users\rin2r\...` pada `scripts/*.ps1` (gunakan `$PSScriptRoot`) dan rapikan `Makefile`.
2. Sinkronkan port `3001` di `keycloak/cifo-realm.json`, satukan/rapikan `docker-compose` + `prometheus.yml` + `alert-rules.yml` + log shipper ke Loki.
3. Perbarui `packages/api-contracts/openapi.yaml` serta rapikan Helm chart `cifo-platform`, Kustomize, dan GitHub Actions CI/CD jika dibutuhkan untuk deployment cluster.
