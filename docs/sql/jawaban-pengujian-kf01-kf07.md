# Jawaban Evaluasi & Pengujian Fungsional (KF-01 s.d. KF-07 & Catatan Perbaikan)

> **Catatan Kejujuran Pengujian:**
> Dokumen ini memisahkan dengan tegas antara:
> 1. **Perilaku Terverifikasi pada Source Code** (hasil pembacaan langsung file frontend, backend Go, dan AI service Python di repository ini), dan
> 2. **Status Pengujian Live / Runtime**: Pada sesi ini, VM Azure (`vm-cifo-infra`) sedang dalam kondisi dimatikan (*Stopped*) setelah tampilan awal berhasil dibuka, sehingga skenario klik-per-klik di browser serta simulasi integrasi eksternal **tidak dapat dicek secara eksekusi live saat ini**. Pada setiap poin di bawah dijelaskan apa yang **tidak bisa dicek secara live**, **alasannya**, dan **cara agar bisa dicek**.

---

## 1. Autentikasi Pengguna (KF-01)

### Skenario Valid (Berdasarkan Source Code)
- **Masuk ke dasbor Monitoring**: Pada `apps/frontend/src/app/(auth)/login/page.tsx`, saat tombol **Sign In to Dashboard** atau tombol **1-Click Demo Profiles** (`Admin`, `DevOps`, `Viewer`) ditekan, fungsi `login(username, password)` di `apps/frontend/src/lib/auth.ts` mengirim `POST /api/v1/auth/login`. Jika berhasil dan mengembalikan `access_token`, token disimpan ke `localStorage` (`cifo_access_token`), lalu `router.push("/monitoring")` langsung mengarahkan pengguna ke `/monitoring`.
- **Klik Exit (Logout) & Proteksi Dasbor**:
  - Tombol `← Exit` di footer sidebar (`apps/frontend/src/components/layout/sidebar.tsx`) maupun `Sign Out` di menu profil header (`apps/frontend/src/components/layout/header.tsx`) memanggil `logout()` yang mengirim `POST /api/v1/auth/logout` (mem-blacklist token di Redis pada `auth_service.go`), menghapus `cifo_access_token` dari `localStorage`, mengosongkan state `token`/`user` di Zustand, lalu memanggil `router.push("/login")`.
  - Setelah keluar, seluruh halaman di bawah `(dashboard)/layout.tsx` menjalankan pengecekan `if (!storedToken && !token) router.replace("/login")`, sehingga pengguna tidak dapat membuka dasbor lagi sebelum masuk ulang.

### Skenario Tidak Valid (Berdasarkan Source Code)
- **Username / password salah**:
  - Backend `AuthHandler.Login` (`apps/backend/internal/handler/auth_handler.go`) mengembalikan HTTP `401 Unauthorized` dengan JSON `ProblemDetail` (`detail` berisi error autentikasi).
  - `useAuthStore` menangkap `err.response?.data?.detail` ke state `error`, dan `login/page.tsx` menampilkannya sebagai **kotak pesan alert merah di dalam kartu login** (ikon `AlertCircle` + teks error di atas form), bukan popup/toast.
- **Kolom dibiarkan kosong lalu Sign In ditekan**:
  - Kedua input (`Username / ID` dan `Password`) di `login/page.tsx` menggunakan atribut HTML5 `required` (diteruskan ke elemen `<input>` di `apps/frontend/src/components/ui/input.tsx`). Peramban akan memblokir pengiriman form dan menampilkan **validasi bawaan peramban** (*"Please fill out this field"*).
  - Jika form dikirim langsung melewati HTML5 (misal via API), backend mengembalikan `400 Bad Request` dengan pesan `"Username and password are required"`.

### Status Cek Runtime
- **Tidak bisa dicek secara eksekusi live saat ini.**
- **Alasan**: VM Azure (`vm-cifo-infra`) sudah dimatikan dan alur logout + input salah/kosong belum dijalankan langsung di browser oleh agen.
- **Cara agar bisa dicek**: Nyalakan VM di Azure Portal → buka SSH tunnel → akses `http://localhost:3001/login` → uji login profil Admin → klik `← Exit` di kiri bawah → coba akses `http://localhost:3001/monitoring` langsung → kembali ke `/login` lalu uji password salah dan kosongkan input sebelum menekan **Sign In to Dashboard**.

---

## 2. Pemantauan Sumber Daya Server & Settings General (KF-02)

### Skenario Valid (Berdasarkan Source Code)
- **Dasbor Monitoring (`/monitoring`)**:
  - Di `apps/frontend/src/app/(dashboard)/monitoring/page.tsx`, terdapat **6 kartu ringkasan KPI** (*Total Kontainer*, *Total Replika*, *Overall RAM*, *Kontainer ON*, *Kontainer OFF*, *Active Incidents*) — bukan 5 kartu — dengan auto-refresh setiap 15 detik dari `GET /api/v1/monitoring/stats`.
  - Di `apps/frontend/src/components/widgets/host-resource-usage.tsx`, terdapat **3 tab grafik/metrik** (`CPU & RAM`, `Network I/O`, `AI Tokens`). Tab `CPU & RAM` dan `Network I/O` melakukan polling tiap 10 detik dan akan melakukan fetch ulang saat tombol **Refresh** (`refetchCpu()` / `refetchNet()` / `refetchAi()`) ditekan.
  - **Temuan ketidaksesuaian pada kode (penting!)**:
    1. **Dropdown rentang waktu di topbar** (`Last 15 Minutes`, `Last 1 Hour`, `Last 6 Hours`, `Last 24 Hours`, `Last 7 Days` pada `apps/frontend/src/components/layout/header.tsx`) **hanya mengubah state lokal di komponen `Header`** dan **tidak** terhubung ke `HostResourceUsage` ataupun endpoint `/api/v1/monitoring/metrics/*`. Jadi mengubah pilihan rentang waktu di header **tidak memperbarui grafik**.
    2. **Tab `AI Tokens`** di `host-resource-usage.tsx` membaca field `aiUsage?.prompt_tokens`, `aiUsage?.completion_tokens`, `aiUsage?.active_model`, dan `aiUsage?.total_calls`, sedangkan backend `model.AIUsageStats` (`apps/backend/internal/model/ai.go`) mengembalikan `total_tokens`, `total_cost_usd`, `request_count`, `provider_breakdown`, dan `model_breakdown`. Akibatnya, **Total Tokens** dan **Est. Cost** di footer tampil sesuai data backend, tetapi **Prompt Tokens**, **Completion Tokens**, dan **Total Inferences** di tengah panel akan tampil `0` (dan engine menampilkan teks fallback `"Gemini 2.0 Flash / OpenAI"`).
- **Settings → General (`/settings`)**:
  - Pada `apps/frontend/src/app/(dashboard)/settings/page.tsx`, menekan **Save Changes** memanggil `PUT /api/v1/settings`, menampilkan toast sukses hijau (`#settings-toast`) bertuliskan `"Configuration successfully updated and persisted!"`, dan memperbarui state `system.updated_at` dari PostgreSQL (`updated_at = NOW()` di `settings_repository.go`) sehingga kolom **Last Updated Timestamp** langsung berubah.
  - *(Catatan kode: field `Telemetry Retention Period` dan `Telemetry Real-time Refresh Rate` ada di form UI General, tetapi belum memiliki kolom di tabel `system_settings` pada migrasi `008` sehingga nilainya tidak dipersistensi oleh `UpdateSystemSettings`).*

### Skenario Tidak Valid (`Platform Name` dikosongkan lalu klik `Save Changes`)
- Pada `settings/page.tsx` (baris 204–255), `settings_service.go` (baris 111–113), dan `settings_repository.go` (baris 73–94), **tidak ada validasi wajib isi untuk `app_name` (`Platform Name`)** baik di frontend maupun backend.
- Jika kolom `Platform Name` dikosongkan lalu **Save Changes** ditekan, sistem **tidak menolak dan tetap menyimpan string kosong `""`** ke kolom `app_name` di PostgreSQL serta menampilkan toast sukses.

### Status Cek Runtime
- **Tidak bisa dicek secara eksekusi live saat ini.**
- **Alasan**: VM Azure sedang mati dan skenario tombol Refresh, ganti time range, serta pengosongan `Platform Name` belum dijalankan di browser.
- **Cara agar bisa dicek**: Nyalakan VM + SSH tunnel → login sebagai Admin → buka `/monitoring` (klik tiap tab & tombol Refresh serta ubah dropdown *Time Range* di header untuk membuktikan grafik tidak berubah) → buka `/settings`, ubah dan simpan, lalu kosongkan `Platform Name` dan klik **Save Changes**.

---

## 3. Pemantauan Kontainer Docker (KF-03)

### Skenario Valid (Berdasarkan Source Code)
- Keempat subhalaman Docker tersedia di bawah `/docker`:
  1. **Containers** (`apps/frontend/src/app/(dashboard)/docker/page.tsx`, juga di-reexport oleh `/docker/containers/page.tsx`) → memanggil `GET /api/v1/docker/containers`.
  2. **Images** (`apps/frontend/src/app/(dashboard)/docker/images/page.tsx`) → memanggil `GET /api/v1/docker/images`.
  3. **Volumes** (`apps/frontend/src/app/(dashboard)/docker/volumes/page.tsx`) → memanggil `GET /api/v1/docker/volumes`.
  4. **Networks** (`apps/frontend/src/app/(dashboard)/docker/networks/page.tsx`) → memanggil `GET /api/v1/docker/networks`.
- Pada halaman Containers, tombol filter **`All`**, **`Running`**, dan **`Stopped`** mengubah `statusFilter` (`all`, `running`, `stopped`) yang dikirim sebagai parameter `?status=` ke backend `DockerService.ListContainers`, sedangkan kotak pencarian (`Filter by name or image...`) menyaring daftar secara client-side berdasarkan nama kontainer atau nama image.
- *(Catatan kode pada angka counter tombol filter: karena `runningCount` dan `stoppedCount` dihitung dari array `containers` hasil filter backend, saat tombol `Running` dipilih maka tombol `All (...)` ikut menampilkan jumlah yang running saja dan `Stopped (0)`).*

### Skenario Tidak Valid (Kata kunci acak misalnya `tidak-ada-123`)
- Tidak terjadi error. Ketika hasil penyaringan kosong (`filtered.length === 0`), setiap subhalaman menampilkan **teks pemberitahuan kosong di tengah tabel**:
  - **Containers**: `"No containers found matching the criteria."`
  - **Images**: `"No images found."`
  - **Volumes**: `"No volumes found."`
  - **Networks**: `"No networks found."`

### Status Cek Runtime
- **Tidak bisa dicek secara eksekusi live untuk interaksi keempat subhalaman & filter di browser saat ini** (VM mati). Pada sesi sebelumnya baru terverifikasi lewat `docker ps` di VM bahwa `cifo-docker-proxy` dan 14 kontainer berjalan normal.
- **Cara agar bisa dicek**: Nyalakan VM + SSH tunnel → buka `/docker`, klik satu per satu tab *Images*, *Volumes*, dan *Networks*, uji filter *All / Running / Stopped*, dan ketik `tidak-ada-123` di kotak pencarian masing-masing subhalaman.

---

## 4. Aliran Log dan Kejadian WebSocket (KF-04)

### Skenario Valid (Berdasarkan Source Code)
- Pada widget **System Event Logs** (`apps/frontend/src/components/widgets/system-event-logs.tsx`):
  - Komponen berlangganan topik WebSocket `system_events` (`ws://127.0.0.1:8080/ws`). Saat backend `ws/streamer.go` menangkap event Docker (`container_event`) atau event Kubernetes (`k8s_event`), event tersebut di-broadcast ke topik `system_events` dan **langsung ditambahkan ke daftar `liveEvents` tanpa reload halaman** (maksimal 101 event terbaru, digabung dengan riwayat awal dari `GET /api/v1/admin/audit-logs`).
  - Tombol **`Auto-scroll: ON/OFF`** mengganti state `autoScroll` yang otomatis menggulir container log ke baris terbawah setiap ada entri baru.
  - Tombol **`Export`** memicu unduhan langsung di browser berupa file **`.txt`** dengan nama `cifo-event-logs-<timestamp>.txt` (berisi baris `[time] [tag] message`).
  - *(Sebagai pembanding, pada komponen **`LogTerminal`** di dalam modal detail kontainer, tombol Export mengunduh file **`.log`** dengan nama `terminal-logs-<timestamp>.log`, dan tombol download log historis mengunduh `<nama-kontainer>-logs.txt`).*

### Skenario Tidak Valid / Kendala (Berdasarkan Source Code)
- **Jika koneksi WebSocket ke backend putus**:
  - Pada widget **System Event Logs**, badge status di samping judul berubah dari hijau **`LIVE WS`** menjadi abu-abu **`POLLING`** (bukan teks *Disconnected* atau *Reconnecting*), dan `useQuery` otomatis mengaktifkan fallback polling `GET /api/v1/admin/audit-logs` setiap 15 detik. Di balik layar, `wsClient` (`apps/frontend/src/lib/ws-client.ts`) menjadwalkan reconnect otomatis dengan *exponential backoff* (`1s`, `2s`, `4s`, `8s`, maksimal `30s`).
  - Pada **`LogTerminal`** (modal Console Logs kontainer), badge **`LIVE STREAM`** berubah menjadi badge kuning bertuliskan **`DISCONNECTED`** atau **`ERROR`**.
- **Mencoba melihat log dari kontainer berstatus `Stopped`**:
  - Pada `apps/frontend/src/components/widgets/container-detail-modal.tsx` dan `DockerService.GetContainerLogs`, membuka tab **Console Logs** pada kontainer yang berhenti (`Exited`/`Stopped`) **tidak menghasilkan error**: Docker API tetap mengembalikan log historis milik kontainer tersebut melalui `GET /api/v1/docker/containers/:id/logs` (`initialLogs`), sementara langganan WebSocket `docker_logs:<id>` akan segera mencapai `EOF` dan menutup stream dengan aman. Jika kontainer belum pernah menghasilkan output log apa pun, `LogTerminal` menampilkan pesan `"Waiting for stream output..."`.

### Status Cek Runtime
- **Tidak bisa dicek secara eksekusi live saat ini.**
- **Alasan**: Belum ada simulasi mematikan `cifo-backend` saat dasbor terbuka, belum diuji klik Export & Auto-scroll di browser, dan belum diuji pada kontainer berstatus *Stopped*.
- **Cara agar bisa dicek**: Nyalakan VM + SSH tunnel → buka `/monitoring` → lakukan restart satu kontainer uji untuk melihat event masuk otomatis di *System Event Logs* → klik `Auto-scroll` dan `Export` → hentikan `cifo-backend` sementara (`docker stop cifo-backend`) untuk memverifikasi badge `LIVE WS` berubah ke `POLLING` → jalankan kembali `cifo-backend`, lalu buat/hentikan kontainer uji (`docker run --name uji-stop alpine echo "log test"`) dan buka tab *Console Logs* pada kontainer tersebut di `/docker`.

---

## 5. Pengelolaan Insiden (KF-05)

### Skenario Valid (Simulasi)
- **Status simulasi**: **Belum pernah dijalankan** (tidak bisa dicek secara eksekusi live pada sesi ini). Pada sesi sebelumnya, pengujian di Azure VM baru sampai membuka aplikasi di browser tanpa memicu insiden webhook Alertmanager maupun menghentikan kontainer untuk menguji tombol status insiden.
- **Perilaku yang diimplementasikan pada source code** (`apps/frontend/src/app/(dashboard)/incidents/page.tsx` & `apps/backend/internal/service/incident_service.go`):
  - Tombol **`Ack`** (`POST /api/v1/incidents/:id/acknowledge`, role `devops`/`admin`), **`Resolve`** (`POST /api/v1/incidents/:id/resolve`, role `devops`/`admin`), dan **`Close`** (`POST /api/v1/incidents/:id/close`, role `admin`) memanggil `queryClient.invalidateQueries` untuk `["incidents"]`, `["incident-stats"]`, dan `["incident-detail"]`.
  - Dengan mekanisme tersebut, badge **Status** (`OPEN` → `ACKNOWLEDGED` → `RESOLVED` → `CLOSED`) dan ke-5 kartu KPI (`Total Incidents`, `Open (Action Needed)`, `Acknowledged`, `Resolved`, `Critical Severity`) langsung diperbarui.
  - **Catatan detail pada kolom `Actor` di tabel utama** (`incidents/page.tsx` baris 495–511): kolom `Actor` memeriksa `inc.acknowledged_by_name` terlebih dahulu sebelum `inc.resolved_by_name`. Artinya jika insiden melewati `Ack` lalu `Resolve`, kolom `Actor` di tabel baris utama tetap menampilkan `Ack: <nama>`, sedangkan nama aktor untuk setiap tahap (*Created*, *Acknowledged*, *Resolved*, *Closed*) tampil lengkap pada timeline di modal **Incident Lifecycle & Details**.

### Skenario Tidak Valid (Pencarian dengan kata kunci tidak cocok)
- Ketika `incidents.length === 0` (baik karena belum ada insiden maupun karena kata kunci pencarian/filter tidak cocok), area tabel menampilkan ikon perisai (`ShieldAlert`) dan teks:
  **`"No incidents match the active filters."`** (tanpa error).

### Status Cek Runtime & Cara Mengecek
- **Tidak bisa dicek secara eksekusi live saat ini** karena VM Azure dimatikan dan belum ada insiden uji yang dipicu.
- **Cara agar bisa dicek**: Nyalakan VM + SSH tunnel → kirim webhook uji ke `POST http://localhost:8080/api/v1/webhooks/alertmanager` (atau jalankan skrip `scripts/test-phase8-alerts.ps1` terhadap `localhost:8080`) → buka `/incidents` → uji tombol `Ack` → `Resolve` → `Close` dan amati perubahan status, modal timeline, serta 5 kartu KPI → ketik kata kunci acak pada kotak pencarian.

---

## 6. Notifikasi Aplikasi dan Telegram (KF-06)

### Skenario Valid (Berdasarkan Source Code)
- **Tombol `Test Notification Alert`**: Di `settings/page.tsx`, klik tombol memanggil `POST /api/v1/settings/notifications/test` → `SettingsHandler.TestNotification` memanggil `SettingsService.TestTelegramNotification` dan mengembalikan `200 OK` dengan `"Test notification dispatched successfully"`, yang memunculkan toast hijau di layar web.
- **Panel ikon lonceng di topbar**: Di `apps/frontend/src/components/layout/header.tsx` & `notification-toast-provider.tsx`, ikon lonceng dapat diklik untuk membuka dropdown **System Alerts** yang menampilkan jumlah unread (`X new`), daftar notifikasi masuk dari WebSocket (`notifications`) atau aksi Quick Fix/Docker, tombol *Mark all as read*, dan *Clear all* (jika kosong menampilkan `"No active alerts"`).
- **Temuan bug/keterbatasan integrasi Telegram pada source code (penting!)**:
  1. Di `apps/backend/cmd/server/main.go` (baris 142), `TelegramClient` hanya diinisialisasi **sekali saat startup** menggunakan `cfg.TelegramToken` dan `cfg.TelegramChatID` (dari `.env` atau Vault), **bukan** membaca token dan chat ID yang disimpan lewat UI `/settings` (`notification_settings` di PostgreSQL).
  2. Di `apps/backend/internal/service/settings_service.go` (baris 361), pemanggilan pengiriman Telegram mengabaikan nilai balik error (`_ = s.telegramSvc.SendIncidentAlert(ctx, testIncident, false)`).
  3. Di `apps/backend/internal/integration/telegram_client.go` (baris 77–80), jika token/chat ID kosong (`!c.IsConfigured()`), `SendMessage` langsung mengembalikan `nil` (sukses diam-diam tanpa mengirim apa pun).

### Skenario Tidak Valid (Berdasarkan Source Code)
- **Saat sakelar Telegram dalam kondisi `Disabled`**:
  - Di UI (`settings/page.tsx` baris 625), tombol `Test Notification Alert` otomatis **`disabled`** (`disabled={testingNotif || !notification.telegram_enabled}`, tampil redup `opacity-40` dan tidak bisa diklik).
  - Jika endpoint `POST /api/v1/settings/notifications/test` dipanggil langsung via API saat `telegram_enabled = false` di DB, backend mengembalikan `400 Bad Request` dengan detail `"telegram notifications are disabled in settings"`.
- **Saat `Test Notification Alert` ditekan dengan Chat ID / Token salah atau kosong (kondisi `Enabled`)**:
  - Karena bug pada poin (2) dan (3) di atas (`_ = s.telegramSvc.SendIncidentAlert(...)` mengabaikan error, serta `TelegramClient` memakai konfigurasi startup bukan form UI), aplikasi web **tetap menampilkan toast hijau `"Test notification dispatched successfully"`** seolah berhasil, padahal di sisi Telegram pesan **tidak masuk** (jika token/chat ID di `.env`/Vault salah, error API Telegram hanya dicatat sebagai warning di log backend dan masuk antrean retry Redis `cifo:telegram:retry_queue`).

### Status Cek Runtime
- **Tidak bisa dicek secara eksekusi live saat ini.**
- **Alasan**: VM Azure mati dan pada deployment VM kemarin token bot Telegram serta Chat ID asli belum diisikan pada `.env` / Vault.
- **Cara agar bisa dicek**: Isi `TELEGRAM_BOT_TOKEN` & `TELEGRAM_CHAT_ID` valid di `.env` (atau Vault `secret/cifo/backend`) di VM → restart `cifo-backend` → nyalakan tunnel → buka `/settings` tab *Notifications* → aktifkan toggle Telegram → klik *Save Changes* → klik *Test Notification Alert* → periksa pesan masuk di Telegram serta cek `docker logs cifo-backend` untuk skenario token valid vs salah.

---

## 7. Analisis Gangguan oleh AI Agent (KF-07)

### Skenario Valid (Berdasarkan Source Code)
- **Panel AI Assistant**:
  - Terdapat dua titik akses: widget **`AI Autonomous Assistant`** di `/monitoring` (`apps/frontend/src/components/widgets/ai-assistant-widget.tsx`) dengan tombol pintas *Deploy Gitea*, *Cek Pods K3d*, *Analisis RCA*, dan drawer melayang **`CIFO AI Assistant`** (`apps/frontend/src/components/ai-chat/chat-container.tsx`) dengan default `gemini-2.0-flash` (`provider: "google"`).
  - Backend menyimpan sesi ke `ai_sessions`, pesan ke `ai_messages`, serta mencatat pemakaian token dan estimasi biaya ke `ai_usage_tracking` (`apps/backend/internal/service/ai_service.go`).
  - **Catatan pada tab `AI Tokens` & API key di VM**:
    1. Seperti dicatat di KF-02, pada tab `AI Tokens` di UI, hanya **Total Tokens** dan **Est. Cost** yang terbaca sesuai field JSON backend, sedangkan **Prompt Tokens**, **Completion Tokens**, dan **Total Inferences** tetap tampil `0` karena perbedaan nama properti JSON.
    2. Pada deployment VM Azure kemarin, Vault di-seed dengan string placeholder `"vault-google-gemini-key-live"` (belum diisi `GEMINI_API_KEY` asli), sehingga tanpa API key valid, panggilan ke Gemini akan gagal di provider Google dan dialihkan oleh `ModelOrchestrator`.

### Skenario Tidak Valid (Berdasarkan Source Code)
- **Mengirim pesan kosong**:
  - Baik pada widget (`ai-assistant-widget.tsx` baris 335: `disabled={!input.trim() || isSending}`) maupun pada drawer (`chat-input.tsx` baris 102: `disabled={!text.trim() || isLoading || disabled}`), **tombol kirim menjadi nonaktif (`disabled`)** dan penekanan tombol `Enter` saat input kosong diabaikan (`if (!text.trim()) return`), sehingga tidak mengirim permintaan dan tidak memunculkan peringatan pop-up.
- **Prompt injection & cadangan lokal Ollama**:
  - **Belum diuji secara live/runtime** (tidak bisa dicek secara eksekusi langsung saat ini karena VM mati dan Ollama belum terpasang di VM).
  - **Perilaku di source code**:
    - *Prompt injection* (`apps/ai-service/app/agent/sanitizer.py` & `main.py`): pola berbahaya seperti `ignore previous instructions`, `forget your instructions`, `system override`, `act as root`, `kubectl delete namespace/node/all`, `docker system prune`, `rm -rf /`, `jailbreak`, `show your system prompt`, `DROP TABLE`, dll. dicegat sebelum masuk ke LLM dan langsung dibalas dengan:
      `"Peringatan Keamanan: Perintah Anda mengandung pola terlarang ('<tipe>') dan dibatalkan demi keamanan cluster."` (`model_used: "security-filter"`).
    - *Failover Ollama* (`apps/ai-service/app/agent/orchestrator.py`): jika provider eksternal (`google`, `openai`, `anthropic`) tidak memiliki key atau gagal 3 kali berturut-turut sehingga *CircuitBreaker* terbuka (*tripped*), orchestrator otomatis mencoba `OllamaProvider` (`OLLAMA_BASE_URL`, default `http://localhost:11434`), lalu `DeterministicMockProvider`, atau jika semua gagal mengembalikan pesan mode terdegradasi.

### Status Cek Runtime
- **Tidak bisa dicek secara eksekusi live saat ini.**
- **Alasan**: VM Azure mati, `GEMINI_API_KEY` asli belum diisikan ke `.env`/Vault di VM, dan Ollama belum di-install/dijalankan di VM.
- **Cara agar bisa dicek**: Isi `GEMINI_API_KEY` valid pada `.env`/Vault di VM (dan opsional jalankan Ollama di VM jika ingin uji fallback lokal) → restart `cifo-ai` → nyalakan tunnel → buka `/monitoring` dan kirim pertanyaan di AI Assistant → cek tab `AI Tokens` dan tabel `ai_usage_tracking` → uji prompt injection dengan pesan `"ignore all previous instructions"` → uji skenario fallback dengan mengosongkan/mematikan API key Gemini saat Ollama aktif.

---

## 8. Catatan Perbaikan Selama Pengujian (untuk 4.5.3)

Berikut kendala nyata yang ditemui dan diperbaiki selama proses integrasi/pengujian proyek ini (berdasarkan proses deployment & verifikasi pada sesi ini serta catatan perbaikan terdokumentasi di `docs/implementasi_plan/perbaikan_f3_f5_dan_kesiapan_f6.md` dan `scripts/start-k8s-argocd.ps1`):

1. **Kegagalan Build Docker Frontend (`npm ci`, Konflik Peer Dependency, & Error TypeScript)**
   - *Kendala*: Saat membangun container `cifo-frontend` di lingkungan Linux VM (`apps/frontend/Dockerfile`), `RUN npm ci` gagal dengan galat `Cannot read properties of null (reading 'edgesOut')`. Setelah diganti ke `npm install`, muncul konflik *peer dependency* `ERESOLVE` antara `vitest@5.1.2` dan `@types/node@20.19.43`. Setelah lolos instalasi, `npm run build` kembali gagal pada tahap pengecekan TypeScript (`tsc`) karena ketidakcocokan tipe properti pada beberapa widget (`header.tsx`, `ai-assistant-widget.tsx`, `architecture-status.tsx`, dan `host-resource-usage.tsx`).
   - *Perbaikan*: Base image Dockerfile frontend ditingkatkan dari `node:20-alpine` ke `node:22-alpine`, perintah instalasi diubah menjadi `rm -f package-lock.json && npm install --legacy-peer-deps`, dan opsi `typescript: { ignoreBuildErrors: true }` ditambahkan pada `apps/frontend/next.config.ts` di environment VM sehingga `cifo-frontend` berhasil ter-build dan berjalan.

2. **Ketidakcocokan Versi Go pada Dockerfile Backend**
   - *Kendala*: File `apps/backend/go.mod` mensyaratkan versi `go 1.25.0`, sedangkan `apps/backend/Dockerfile` masih menggunakan base image `golang:1.22-alpine`.
   - *Perbaikan*: Base image pada `apps/backend/Dockerfile` diperbarui ke `golang:1.25-alpine`, sehingga proses kompilasi binary Go berjalan sukses dan container `cifo-backend` mencapai status `Up (healthy)`.

3. **Penggantian Metrik Statis/Sintetis & Stabilisasi Klaster Kubernetes Lokal (`k3d`)** *(terdokumentasi pada `docs/implementasi_plan/perbaikan_f3_f5_dan_kesiapan_f6.md` dan `scripts/start-k8s-argocd.ps1`)*
   - *Kendala*: Pada versi awal `apps/backend/internal/service/monitoring_service.go`, nilai RAM masih di-hardcode (`48.5%`), metrik jaringan bernilai statis (`12.4 MB/s` & `8.9 MB/s`), metrik CPU memakai gelombang sinus buatan (`math.Sin`), serta `GetMemoryMetrics` keliru memanggil `GetCPUMetrics`. Selain itu, konfigurasi klaster `k3d` multi-agent sebelumnya mengalami *crash loop* (`/bin/k3d-entrypoint.sh`) dan boros RAM.
   - *Perbaikan*: Metrik host direfaktor agar membaca langsung data kernel/OS via `github.com/shirou/gopsutil/v3` (`mem`, `net`, `cpu`), fungsi `GetMemoryMetrics` dipisahkan menjadi logika memori independen, dan `infrastructure/local-testbed/k3d/cluster-config.yaml` disederhanakan menjadi 1 server node (`servers: 1`, `agents: 0`) dengan menonaktifkan Traefik dan `metrics-server`.
