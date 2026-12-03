# Shortly

URL shortener yang dibuat dengan Go, dikerjakan bertahap sebagai project belajar backend.
Saat ini masih berupa API sederhana dengan penyimpanan di memori; database dan frontend menyusul.

## Fitur saat ini

- Membuat short link dari URL panjang (`POST /api/links`)
- Redirect dari short code ke URL asli dengan status `302` (`GET /{code}`)
- Validasi URL: hanya `http` dan `https` yang diterima (`javascript:` dan sejenisnya ditolak)
- Aman dipakai banyak request bersamaan (map dilindungi `sync.RWMutex`)
- Unit test untuk create dan redirect

> Catatan: data disimpan di memori, jadi semua link hilang saat server restart.

## Tech stack

- Go 1.22+ (hanya standard library, router `net/http`)
- [air](https://github.com/air-verse/air) untuk live reload saat development

## Menjalankan

```bash
git clone https://github.com/<username>/shortly.git
cd shortly
go run ./cmd/api
```

Server berjalan di `http://localhost:8080`.

Dengan live reload:

```bash
go install github.com/air-verse/air@latest
air
```

Menjalankan test:

```bash
go test ./...
```

## API

| Method | Path | Keterangan |
|---|---|---|
| GET | `/healthz` | Cek server hidup |
| GET | `/hello?name=Budi` | Endpoint latihan |
| POST | `/api/links` | Buat short link |
| GET | `/{code}` | Redirect ke URL asli (302) |

### Buat short link

```bash
curl -X POST http://localhost:8080/api/links \
  -H "Content-Type: application/json" \
  -d '{"target_url":"https://go.dev"}'
```

Response `201 Created`:

```json
{ "code": "aB3xYz9", "target_url": "https://go.dev" }
```

Error `400 Bad Request` jika body bukan JSON valid atau URL bukan `http`/`https`.

Di Windows PowerShell:

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/links `
  -ContentType "application/json" `
  -Body '{"target_url":"https://go.dev"}'
```

### Redirect

Buka `http://localhost:8080/<code>` di browser, atau:

```bash
curl -i http://localhost:8080/<code>
```

Response `302 Found` dengan header `Location` berisi URL tujuan. Kode yang tidak ada mengembalikan `404`.

## Struktur project

```
cmd/api/
  main.go        # model, store, handler, dan entrypoint (akan dipecah)
  main_test.go   # test
```

## Roadmap

- [x] HTTP server dan endpoint dasar
- [x] Buat short link (penyimpanan di memori)
- [x] Redirect `GET /{code}`
- [ ] Pecah kode ke struktur package (handler, service, store)
- [ ] Penyimpanan ke PostgreSQL
- [ ] Custom alias dan expiry
- [ ] Autentikasi (register, login, JWT)
- [ ] Click tracking asinkron (goroutine + channel)
- [ ] Endpoint statistik dan dashboard React
- [ ] Redis cache dan rate limiting
- [ ] Docker dan deployment
