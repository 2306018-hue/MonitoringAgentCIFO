# Folder Arsip (`sisa/`)

Folder ini menampung berkas-berkas yang sudah tidak digunakan dalam runtime, build, maupun alur kerja aktif repositori agar struktur utama lebih rapi saat didorong ke GitHub:

- **Temp & Sensitif**: `test_ps.txt`, `raw-kubeconfig.yaml` *(diabaikan oleh `.gitignore` agar kunci privat cluster lokal tidak ikut ter-commit)*.
- **Mode Remote Dual-Laptop (Legacy)**: `.env.laptop2-remote.example`, `start-cifo-remote.bat`, `scripts/start-remote.ps1`.
- **Paket & Kontrak Stub Tidak Terpakai**: `packages/eslint-config/`, `packages/theme/`, `packages/api-contracts/proto/` (komunikasi Backend ↔ AI memakai REST `:8000` & `openapi.yaml`).
- **Stub Infrastruktur & Test Kosong**: `infrastructure/kubernetes/charts/cifo-{ai-service,backend,data,frontend}/` (digantikan `charts/cifo-platform`), `infrastructure/terraform/`, `infrastructure/local-testbed/docker-compose.monitoring.yml` (disatukan ke `docker-compose.yml`), `tests/integration/go.mod`, serta `.gitkeep` pada direktori yang sudah berisi berkas.
- **Stub Kode Tidak Terpakai**: `apps/backend/internal/service/service.go`, `apps/backend/internal/integration/integration.go`, `apps/ai-service/app/prompts/summarize_prompt.txt`.
- **Skrip & Dokumen Historis Per-Fase**: `scripts/test-phase*.ps1`, `scripts/complete-fase1.ps1`, `scripts/status-fase1.ps1`, skrip debug ad-hoc (`exec.ps1`, `fix-network.ps1`, `quick-check.ps1`, `test-db-conn.ps1`, `test-monitoring.ps1`, `test-rate-limit.ps1`, `verify-frontend-routes.ps1`), serta catatan perencanaan historis di `docs/implementasi_plan/`, `docs/arsitektur_diskusi/`, dan `docs/implementation_plan riwayat chat`.
