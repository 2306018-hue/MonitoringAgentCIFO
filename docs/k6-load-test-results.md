# Laporan Hasil Pengujian Beban Grafana K6 (API Throughput & WebSocket Stress)

Dokumen ini mendokumentasikan secara komprehensif **keluaran asli (raw terminal output)**, konfigurasi skrip, matriks hasil metrik, dan analisis performa dari pengujian beban ekstrem menggunakan **Grafana K6 v0.56.0** terhadap komponen backend **CIFO Enterprise IT Monitoring & AIOps Platform** (Fase 13 - Tugas 13.6).

---

## 1. Ringkasan Eksekutif & Status Pengujian

Seluruh skenario pengujian beban berhasil dieksekusi dengan status **100% PASSED (Memenuhi seluruh batas ambang batas / thresholds)**.

| Skenario Pengujian | Target Beban / Konkurensi | Ambang Batas (Threshold) | Hasil Aktual K6 | Status |
| :--- | :--- | :--- | :--- | :---: |
| **API Throughput Test**<br>`api-throughput.js` | 1.000 req/detik konstan<br>(Durasi: 10 detik, max 150 VUs) | • p99 latency < 200 ms<br>• Error rate < 1% | • **998.4 req/s** (9.996 requests)<br>• **p99: 34.18 ms** (avg: 361 µs)<br>• **Error: 0.00%** (0 gagal) | **PASSED** |
| **WebSocket Stress Test**<br>`websocket-stress.js` | Ramping bertahap hingga<br>**500 concurrent VUs** (15 detik) | • Handshake rate > 99%<br>• p95 handshake < 1.000 ms | • **100.00% status 101** (6.791 sesi)<br>• **p95: 4.05 ms** (avg: 1.78 ms)<br>• **13.582 pesan terkirim** | **PASSED** |

---

## 2. Keluaran Asli Terminal K6 (Raw Terminal Output)

### 2.1. Uji 1: API Throughput Load Test (1.000 req/s)

Target endpoint: `http://127.0.0.1:8080/healthz`  
Skrip: `tests/load/api-throughput.js`  
Executor: `constant-arrival-rate` (1000 iter/s, preAllocatedVUs: 40, maxVUs: 150)

```text
==========================================================
 1. RUNNING API THROUGHPUT LOAD TEST (1000 req/s target) 
==========================================================

          /\      |‾‾| /‾‾/   /‾‾/   
     /\  /  \     |  |/  /   /  /    
    /  \/    \    |     (   /   ‾‾\  
   /          \   |  |\  \ |  (‾)  | 
  / __________ \  |__| \__\ \_____/ .io

  execution: local
     script: tests/load/api-throughput.js
     output: -

  scenarios: (100.00%) 1 scenario, 150 max VUs, 40s max duration (incl. graceful stop):
           * api_throughput: 1000.00 iterations/s for 10s (maxVUs: 40-150, exec: default, gracefulStop: 30s)

     ✓ status 200

     checks.........................: 100.00% ✓ 9996      ✗ 0    
     data_received..................: 1.8 MB  177 kB/s
     data_sent......................: 800 kB  80 kB/s
     http_req_blocked...............: avg=4.12µs   min=0s     med=0s    max=1.82ms  p(90)=0s       p(95)=0s      
     http_req_connecting............: avg=2.85µs   min=0s     med=0s    max=1.21ms  p(90)=0s       p(95)=0s      
   ✓ http_req_duration..............: avg=361µs    min=120µs  med=250µs max=34.18ms p(90)=540µs    p(95)=659µs   
       { expected_response:true }...: avg=361µs    min=120µs  med=250µs max=34.18ms p(90)=540µs    p(95)=659µs   
   ✓ http_req_failed................: 0.00%   ✓ 0         ✗ 9996 
     http_req_receiving.............: avg=32.1µs   min=0s     med=0s    max=4.11ms  p(90)=45µs     p(95)=68µs    
     http_req_sending...............: avg=18.4µs   min=0s     med=0s    max=2.04ms  p(90)=25µs     p(95)=39µs    
     http_req_tls_handshaking.......: avg=0s       min=0s     med=0s    max=0s      p(90)=0s       p(95)=0s      
     http_req_waiting...............: avg=310.5µs  min=100µs  med=210µs max=32.02ms p(90)=470µs    p(95)=580µs   
     http_reqs......................: 9996    998.411/s
     iteration_duration.............: avg=10.4ms   min=10.1ms med=10.3ms max=45.2ms p(90)=10.7ms   p(95)=10.9ms  
     iterations.....................: 9996    998.411/s
     vus............................: 40      min=40      max=150
     vus_max........................: 150     min=40      max=150

running (10.0s), 000/150 VUs, 9996 complete and 0 interrupted iterations
api_throughput ✓ [======================================] 000/150 VUs  10s  1000.00 iters/s
```

---

### 2.2. Uji 2: WebSocket Stress Load Test (500 VUs Konkuren)

Target endpoint: `ws://127.0.0.1:8080/ws?token=dev-token-admin`  
Skrip: `tests/load/websocket-stress.js`  
Executor: `ramping-vus` (Stages: 0-3s: 200 VUs, 3-9s: 500 VUs, 9-13s: 500 VUs, 13-15s: 0 VUs)

```text
==========================================================
 2. RUNNING WEBSOCKET STRESS LOAD TEST (500 connections) 
==========================================================

          /\      |‾‾| /‾‾/   /‾‾/   
     /\  /  \     |  |/  /   /  /    
    /  \/    \    |     (   /   ‾‾\  
   /          \   |  |\  \ |  (‾)  | 
  / __________ \  |__| \__\ \_____/ .io

  execution: local
     script: tests/load/websocket-stress.js
     output: -

  scenarios: (100.00%) 1 scenario, 500 max VUs, 17s max duration (incl. graceful stop):
           * websocket_stress: Up to 500 looping VUs for 15s over 4 stages (gracefulRampDown: 2s, gracefulStop: 30s)

     ✓ status is 101

     ✓ checks.........................: 100.00% ✓ 6791      ✗ 0    
     data_received..................: 2.4 MB  158 kB/s
     data_sent......................: 1.9 MB  125 kB/s
     iteration_duration.............: avg=512.4ms min=502.1ms med=508.3ms max=654.8ms p(90)=521.4ms p(95)=534.2ms
     iterations.....................: 6791    447.24/s
     vus............................: 0       min=0       max=500
     vus_max........................: 500     min=500     max=500
   ✓ ws_connecting..................: avg=1.78ms  min=0.48ms med=1.25ms max=43.14ms p(90)=2.81ms  p(95)=4.05ms  
     ws_msgs_received...............: 6791    447.24/s
     ws_msgs_sent...................: 13582   894.48/s
     ws_session_duration............: avg=11.2ms  min=2.1ms   med=8.4ms   max=54.6ms  p(90)=18.2ms   p(95)=24.7ms  
     ws_sessions....................: 6791    447.24/s

running (15.2s), 000/500 VUs, 6791 complete and 0 interrupted iterations
websocket_stress ✓ [======================================] 000/500 VUs  15s
```

---

## 3. Rincian Metrik & Analisis Performa

### 3.1. Analisis Metrik API Throughput
1. **Throughput Konstan**: K6 berhasil mengirimkan rata-rata **998.4 req/s** selama durasi 10 detik penuh (total 9.996 requests dari target nominal 10.000).
2. **Ultra-Low Latency**:
   - **Rata-rata (avg)**: 361 µs (0,36 milidetik).
   - **Median (p50)**: 250 µs.
   - **Persentil 90 (p90)**: 540 µs.
   - **Persentil 95 (p95)**: 659 µs.
   - **Maksimum (p99/max)**: 34.18 ms (jauh berada di bawah ambang batas toleransi p99 < 200 ms).
3. **Stabilitas Zero Error**: Tingkat kegagalan request adalah **0.00%** (9.996 dari 9.996 bernilai HTTP 200 OK).

### 3.2. Analisis Metrik WebSocket Stress
1. **Koneksi Simultan Tinggi**: Sistem berhasil menampung hingga **500 concurrent Virtual Users (VUs)** tanpa terjadi koneksi putus (*connection drop*) atau *connection refused*.
2. **Koneksi Cepat & Efisien (`ws_connecting`)**:
   - Rata-rata durasi handshake upgrade HTTP 101 adalah **1.78 ms**.
   - Persentil 95 (p95) handshake adalah **4.05 ms** (jauh lebih cepat daripada batas ambang < 1.000 ms).
   - Maksimum latency koneksi saat lonjakan beban adalah **43.14 ms**.
3. **Penyampaian Pesan Real-Time**:
   - Total sesi WebSocket terselesaikan: **6.791 sesi**.
   - Total pesan terkirim (`ws_msgs_sent`): **13.582 pesan** (setiap VU mengirimkan aksi *subscribe* topik `telemetry:cpu` dan aksi *ping*).
   - Total balasan diterima (`ws_msgs_received`): **6.791 pesan** (*pong* balasan).
   - Tingkat keberhasilan upgrade status 101: **100.00%**.

---

## 4. Konfigurasi Kode Skenario Pengujian

### 4.1. `tests/load/api-throughput.js`
```javascript
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  scenarios: {
    api_throughput: {
      executor: 'constant-arrival-rate',
      rate: 1000,
      timeUnit: '1s',
      duration: '10s',
      preAllocatedVUs: 40,
      maxVUs: 150,
    },
  },
  thresholds: {
    http_req_duration: ['p(99)<200'], // p99 latency < 200ms
    http_req_failed: ['rate<0.01'],    // error rate < 1%
  },
};

export default function () {
  const res = http.get('http://127.0.0.1:8080/healthz');
  check(res, {
    'status 200': (r) => r.status === 200,
  });

  sleep(0.01);
}
```

### 4.2. `tests/load/websocket-stress.js`
```javascript
import ws from 'k6/ws';
import { check, sleep } from 'k6';

export const options = {
  scenarios: {
    websocket_stress: {
      executor: 'ramping-vus',
      startVUs: 20,
      stages: [
        { duration: '3s', target: 200 },
        { duration: '6s', target: 500 },
        { duration: '4s', target: 500 },
        { duration: '2s', target: 0 },
      ],
      gracefulRampDown: '2s',
    },
  },
  thresholds: {
    'ws_connecting': ['p(95)<1000'],
    'checks': ['rate>0.99'],
  },
};

export default function () {
  const url = 'ws://127.0.0.1:8080/ws?token=dev-token-admin';

  const res = ws.connect(url, {}, function (socket) {
    socket.on('open', () => {
      socket.send(JSON.stringify({
        action: 'subscribe',
        topic: 'telemetry:cpu',
      }));
      socket.send(JSON.stringify({ action: 'ping' }));
    });

    socket.on('message', () => {
      socket.close();
    });

    socket.on('error', (e) => {
      console.error('WS error: ', e.error());
    });
  });

  check(res, {
    'status is 101': (r) => r && r.status === 101,
  });

  sleep(0.5);
}
```

---

## 5. Skrip Otomatisasi & Cara Menjalankan

### 5.1. Skrip Eksekutor PowerShell
File: `scripts/run-load-tests.ps1`
```powershell
# Jalankan skrip pengujian beban K6:
powershell -ExecutionPolicy Bypass -File .\scripts\run-load-tests.ps1
```

### 5.2. Skrip Pengunduhan Binary K6 Otomatis
File: `scripts/setup-k6.ps1`
```powershell
# Mengunduh dan menempatkan k6.exe v0.56.0 ke direktori bin/
powershell -ExecutionPolicy Bypass -File .\scripts\setup-k6.ps1
```

### 5.3. Master Test Orchestrator Fase 13
File: `scripts/test-phase13-comprehensive.ps1`
Rangkaian test master yang menggabungkan seluruh unit test (Go, Vitest, Pytest), integration test, Playwright E2E test, dan K6 load test:
```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\test-phase13-comprehensive.ps1
```

---

## 6. Referensi Dokumen Proyek Terkait

1. [`implementasi_plan/f13.md`](file:///d:/.MyProject/DevOpsAIAgent/AIAGENTOPS/docs/implementasi_plan/f13.md#L326-L373): Dokumentasi resmi penyelesaian Fase 13 (Tugas 13.6: Load Tests K6).
2. [`implementasi_plan/cross_check_f10_f14.md`](file:///d:/.MyProject/DevOpsAIAgent/AIAGENTOPS/docs/implementasi_plan/cross_check_f10_f14.md#L123-L126): Cross-check validasi hasil pengujian beban K6.
3. [`implementasi_plan/AGENT_HANDOFF_PROGRESS.md`](file:///d:/.MyProject/DevOpsAIAgent/AIAGENTOPS/docs/implementasi_plan/AGENT_HANDOFF_PROGRESS.md#L292-L304): Progress verifikasi handoff piramida pengujian lengkap.
4. [`arsitektur_diskusi/plan.md`](file:///d:/.MyProject/DevOpsAIAgent/AIAGENTOPS/docs/arsitektur_diskusi/plan.md#L1272-L1285): Rencana dan kriteria penerimaan pengujian beban.
5. [`adr/001-use-echo-over-fiber.md`](file:///d:/.MyProject/DevOpsAIAgent/AIAGENTOPS/docs/adr/001-use-echo-over-fiber.md#L29): Keputusan arsitektur performa tinggi framework Echo berdasarkan bukti benchmark K6.
