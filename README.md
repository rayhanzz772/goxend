# gobridge

Template REST API Go berbasis Gin dan PostgreSQL. Cocok untuk memulai projek baru tanpa perlu merangkai ulang konfigurasi, koneksi database, layer aplikasi, migrasi, dan command development.

## Stack

| Bagian | Teknologi |
| --- | --- |
| Bahasa | Go 1.27.1 |
| HTTP framework | Gin 1.12.0 |
| Database | PostgreSQL 17 |
| Driver database | `github.com/jackc/pgx/v5` 5.13.0 dengan `pgxpool` |
| Validasi request | `go-playground/validator/v10` bawaan Gin |
| Migrasi | File SQL polos, dijalankan lewat `psql` |
| Command runner | go-task 3.55.0 (`Taskfile.yml`) |
| Script development | PowerShell (`scripts/dev.ps1`) |

Dependensi utama ada dua: Gin dan pgx. `mongo-driver` masih muncul sebagai dependensi tidak langsung karena Gin 1.12 memakai `bson` di package binding. Itu bukan kode Mongo di projek ini.

## Gaya struktur

Layer-first, dengan **handler yang dipisah per modul**. Layer lain berupa file datar dan satu package per folder.

```text
cmd/
└── server/
    └── main.go                  Entrypoint, memanggil app.Run()

internal/
├── app/
│   └── app.go                   Wiring, koneksi DB, shutdown
├── config/
│   └── config.go                Pembaca environment variable
├── server/
│   └── server.go                Gin engine, middleware, rute
├── handler/
│   ├── health.go                GET /healthz
│   ├── note/
│   │   ├── note.go              HTTP handler modul note
│   │   └── note_test.go         Tes handler note
│   └── comment/
│       ├── comment.go           HTTP handler modul comment
│       └── comment_test.go      Tes handler comment
├── model/
│   ├── note.go                  Entitas Note dan error domain
│   └── comment.go               Entitas Comment dan CommentInput
├── repository/
│   ├── note.go                  SQL modul note
│   └── comment.go               SQL modul comment
└── service/
    ├── note.go                  Use case modul note
    └── comment.go               Use case modul comment

migrations/
├── 001_create_notes.sql
└── 002_create_comments.sql

scripts/
└── dev.ps1                      Implementasi semua perintah development

Taskfile.yml                     Daftar perintah ala npm scripts
go.mod / go.sum
.env                             Konfigurasi lokal, tidak di-commit
```

Aturan pentingnya:

- Satu folder hanya boleh satu package Go. Karena itu `internal/model/`, `internal/repository/`, dan `internal/service/` masing-masing memakai satu nama package.
- Handler boleh punya subfolder karena tiap modul memang package terpisah: `internal/handler/note/`, `internal/handler/comment/`.
- Interface didefinisikan di sisi pemakai. `NoteService` ada di handler, `NoteRepository` ada di service. Go tidak butuh kata kunci `implements`.
- wiring concrete implementation dilakukan di `internal/app/app.go`.

### Alur satu request

```text
HTTP request
  -> internal/server/server.go       memilih rute
  -> internal/handler/<modul>        bind JSON, cek parameter, pilih status code
  -> internal/service                tempat aturan bisnis
  -> internal/repository             query SQL ke PostgreSQL
  -> internal/model                  bentuk data yang dikembalikan
  -> HTTP response
```

## Alur penyusunan REST API

Urutannya: DB, model, repository, service, handler, tes, wiring, rute, verifikasi.

Contoh di bawah memakai modul `comment` yang sudah ada di template. Pola ini dipakai ulang untuk modul berikutnya.

### 1. Migrasi dulu

`migrations/002_create_comments.sql`:

```sql
CREATE TABLE IF NOT EXISTS comments (
    id BIGSERIAL PRIMARY KEY,
    note_id BIGINT NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

Jalankan `task migrate`, atau manual: `psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/002_create_comments.sql`.

### 2. Model

`internal/model/comment.go`. Package `model`, bukan `comment`, karena satu folder hanya boleh satu package. Isi: `Comment` dan `CommentInput`. `CommentInput` punya `NoteID` dan `Content` dengan `binding:"required"`.

Error domain ada di `internal/model/note.go`: `ErrNoteNotFound` dan `ErrCommentNotFound`.

### 3. Repository

`internal/repository/comment.go`. Package `repository`. Import model:

```go
import "gobridge/internal/model"
```

Isi: `type Comment`, `NewComment(pool)`, `Create`, `List`, `Get`, `Update`, `Delete`. Semua SQL ada di sini. `List` pakai `WHERE note_id = $1`. `pgx.ErrNoRows` diterjemahkan ke `model.ErrCommentNotFound`.

### 4. Service

`internal/service/comment.go`. Package `service`. Definisikan interface `CommentRepository` di sini, lalu `type Comment`, `NewComment`, dan lima method pass-through. Tempat nanti validasi bisnis.

### 5. Handler

`internal/handler/comment/comment.go`. Package `comment`. Definisikan interface `CommentService` di sini. Method: `Create`, `List`, `Get`, `Update`, `Delete`. `List` baca `?note_id=7` pakai `c.Query`, lalu parse. `writeError` lokal pakai `errors.Is(err, model.ErrCommentNotFound)`.

Rute yang didaftarkan nanti:

```text
POST   /v1/comments
GET    /v1/comments?note_id=7
GET    /v1/comments/:id
PATCH  /v1/comments/:id
DELETE /v1/comments/:id
```

### 6. Tes

`internal/handler/comment/comment_test.go`. Package `comment`. `fakeCommentService`, `httptest`, dua tes: create sukses dan not-found. Sama persis seperti pola note.

### 7. Wiring di app.go

`internal/app/app.go` memakai path flat. Import yang dipakai:

```go
commenthandler "gobridge/internal/handler/comment"
"gobridge/internal/repository"
"gobridge/internal/service"
```

Lalu pakai pool yang sudah ada:

```go
comments := commenthandler.NewComment(
	service.NewComment(repository.NewComment(pool)),
)
httpServer := server.New(cfg.GinMode, cfg.Port, notes, comments)
```

Alias hanya dipakai untuk handler. Package `repository` dan `service` nama sudah unik, jadi tidak perlu alias.

### 8. Rute di server.go

`internal/server/server.go` menerima `comments *commenthandler.Comment`, lalu mendaftarkan lima rute di grup `/v1` seperti pola `notes`.

### 9. Verifikasi

```powershell
gofmt -l .
go vet ./...
go test ./... -count=1
go build ./...
```

Atau ringkas: `task check`. Tidak perlu `go mod tidy` kalau tidak menambah dependency. Lanjut smoke test dengan `task dev`, lalu panggil endpoint dengan `Invoke-RestMethod`.

### Konvensi endpoint

| Aksi | Method dan path | Sukses |
| --- | --- | --- |
| Buat | `POST /v1/<resource>` | `201` plus objek |
| Daftar | `GET /v1/<resource>` | `200` plus array |
| Detail | `GET /v1/<resource>/:id` | `200` plus objek |
| Ubah | `PATCH /v1/<resource>/:id` | `200` plus objek |
| Hapus | `DELETE /v1/<resource>/:id` | `204` tanpa body |

| Error | Status |
| --- | --- |
| JSON rusak atau field wajib kosong | `400` |
| `:id` atau query tidak valid | `400` |
| Data tidak ditemukan | `404` |
| Kegagalan internal | `500` |

Modul baru sebaiknya memakai `204` untuk DELETE. Handler comment saat ini masih mengembalikan `200` plus pesan; itu bukan pola yang perlu ditiru.

### Aturan menjaga layer tetap rapi

- Handler tidak boleh berisi SQL.
- Repository tidak boleh mengimpor Gin.
- Service tidak boleh tahu soal HTTP maupun SQL.
- Interface didefinisikan di sisi pemakai, bukan di sisi implementasi.
- Teruskan `c.Request.Context()` sampai ke query database.
- Cek error domain dengan `errors.Is`, jangan membandingkan string pesan.

## Prasyarat

- Go 1.27.1 terpasang.
- PostgreSQL server berjalan. Template ini diuji dengan PostgreSQL 17.
- `psql` tersedia. Kalau belum masuk PATH, `scripts/dev.ps1` akan mencari otomatis di `C:\Program Files\PostgreSQL\<versi>\bin`.
- go-task untuk menjalankan perintah `task`:

```powershell
go install github.com/go-task/task/v3/cmd/task@latest
```

Pastikan `%GOPATH%\bin` masuk PATH. Cek dengan `task --version`.

Taskfile memanggil `powershell`, jadi template ini ditujukan untuk Windows PowerShell.

## Konfigurasi

Buat file `.env` di root projek:

```dotenv
PORT=8090
GIN_MODE=release
DATABASE_URL="postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"
```

| Variable | Default di kode | Keterangan |
| --- | --- | --- |
| `PORT` | `8090` | Port HTTP server |
| `GIN_MODE` | `debug` | `debug`, `release`, atau `test` |
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/go_template?sslmode=disable` | DSN PostgreSQL |

Perhatikan beda default: `config.go` memakai database `go_template`, sedangkan `scripts/dev.ps1` memakai `postgres`. Selalu pakai `.env` atau jalankan lewat `task` supaya tidak koneksi ke database yang salah.

File `.env` sudah masuk `.gitignore`. Jangan commit kredensial.

## Menjalankan

Lihat semua perintah:

```powershell
task --list
```

Jalankan migrasi, seed opsional, lalu server:

```powershell
task migrate
task seed
task dev
```

`task dev` memblokir terminal. Tekan Ctrl+C untuk shutdown. Server menangkap `SIGINT` dan `SIGTERM`, lalu menutup HTTP server dengan batas 5 detik.

Kalau execution policy memblokir Taskfile, jalankan langsung:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\dev.ps1 check
```

### Daftar perintah

| Perintah | Fungsi |
| --- | --- |
| `task fmt` | `gofmt -w .`, merapikan seluruh file Go |
| `task check` | `gofmt -l`, `go vet`, `go test -count=1`, `go build` |
| `task migrate` | Menjalankan semua `migrations/*.sql` berurutan |
| `task seed` | Menambah satu note contoh, aman diulang |
| `task dev` | `go run ./cmd/server` |
| `task all` | `fmt`, lalu `check`, lalu `migrate` |

Script development otomatis membaca `.env` sebelum menjalankan perintah. Inilah sebabnya `task dev` memakai konfigurasi dari `.env`.

## Endpoint API

Health check:

```text
GET /healthz
```

Note:

```text
POST   /v1/notes
GET    /v1/notes
GET    /v1/notes/:id
PATCH  /v1/notes/:id
DELETE /v1/notes/:id
```

Contoh body untuk `POST` dan `PATCH`:

```json
{
  "title": "Judul catatan",
  "content": "Isi catatan"
}
```

Comment:

```text
POST   /v1/comments
GET    /v1/comments?note_id=1
GET    /v1/comments/:id
PATCH  /v1/comments/:id
DELETE /v1/comments/:id
```

Contoh body untuk `POST` dan `PATCH`:

```json
{
  "note_id": 1,
  "content": "Isi komentar"
}
```

`DELETE /v1/notes/:id` mengembalikan `204` tanpa body. `DELETE /v1/comments/:id` mengembalikan `200` dengan pesan. Error `not found` mengembalikan `404`, validasi gagal mengembalikan `400`.

Contoh pemanggilan:

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8090/v1/notes `
  -ContentType "application/json" `
  -Body '{"title":"Pertama","content":"Halo"}'

Invoke-RestMethod -Uri http://localhost:8090/v1/notes
```

## Testing

```powershell
task check
```

Tes yang ada memakai `httptest` dan fake service, sehingga tidak perlu PostgreSQL berjalan. Cakupannya baru create dan not-found untuk note serta comment. Tes repository dan integrasi database belum ada.

## Catatan dan batasan

- Biner Go tidak membaca `.env` dengan sendirinya. `go run ./cmd/server` langsung akan memakai default di `config.go`. Gunakan `task dev` atau set environment variable secara manual di terminal.
- `module gobridge` hanya cocok untuk penggunaan lokal. Sebelum dipublish atau diimpor projek lain, ganti menjadi path bertipe `github.com/<user>/<repo>`.
- Migrasi dijalankan manual. File saat ini memakai `CREATE TABLE IF NOT EXISTS`, jadi aman diulang. Migrasi `ALTER TABLE` di masa depan perlu mekanisme pencatatan versi agar tidak dijalankan dua kali.
- Belum ada pagination pada endpoint list.
- `http.Server` baru mengatur `ReadHeaderTimeout`. Timeout baca, tulis, dan idle belum dikonfigurasi.
- `mongo-driver` di `go.mod` adalah dependensi tidak langsung dari Gin, bukan bagian dari stack projek ini.
