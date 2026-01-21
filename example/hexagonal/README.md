# Example (Hexagonal)

Contoh cara menggunakan generator dengan arsitektur hexagonal untuk Calculator Service.

## Generate

```bash
# dari root repo generator
fgwgen --proto ./example/hexagonal/proto/calculator.proto --out ./example/hexagonal/generated --arch hexagonal
```

Atau gunakan sample proto bawaan:

```bash
fgwgen --sample --out ./example/hexagonal/generated --arch hexagonal
```

Contoh ganti prefix route:

```bash
fgwgen --proto ./example/hexagonal/proto/calculator.proto --out ./example/hexagonal/generated --route-prefix /v2
```

Jalankan mode gabungan:

```bash
make dev
```

## Output (ringkas)

Lihat `output-tree.txt` untuk struktur direktori hasil generate.

## Catatan

- Jalankan `make generate` di dalam folder output untuk membuat stub gRPC dari proto.
- Jalankan `make tidy` sebelum `go test ./...` jika baru generate.
- `config.example.yaml` tersedia sebagai referensi konfigurasi berbasis file.
- Sesuaikan `example.env` termasuk `SQLITE_DSN`, lalu jalankan gateway/server.
- Usecase `Calculate` menyimpan request/response ke sqlite via `internal/repository/persistence`.
- Stub `Validate()` tersedia di `pkg/validation.go` agar validasi input terpisah dari business logic.
- Wiring sederhana tersedia di `internal/common/runtime/wire.go` untuk inisialisasi store + deps.
- Untuk cek breaking change proto, set `BUF_BREAKING_REF` (mis. `.git#branch=main`) lalu jalankan `make lint-proto`.
- Observability aktif jika `OBSERVABILITY=otel` dan `OTEL_EXPORTER_OTLP_ENDPOINT` diset.
