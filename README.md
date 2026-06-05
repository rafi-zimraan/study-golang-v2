# Belajar Golang Goroutine

Repository pembelajaran tentang **concurrency** di Go, mencakup _goroutine_, _channel_, dan _context_. Seluruh materi ditulis dalam bentuk file `_test.go` sehingga setiap konsep bisa dijalankan dan diamati outputnya secara terpisah.

## Persyaratan

- Go `1.25.6` atau lebih baru
- Module: `belajar_golang_goroutine`

## Struktur Proyek

```
golang_goroutines/
├── go.mod                 # Definisi module & versi Go
├── goroutines_test.go     # Dasar pembuatan goroutine
├── channel_test.go        # Komunikasi antar goroutine via channel
└── context_test.go        # Pengelolaan goroutine dengan context
```

## Materi

### 1. Goroutine — [goroutines_test.go](goroutines_test.go)

Dasar-dasar membuat dan menjalankan goroutine.

| Test | Penjelasan |
|------|------------|
| `TestCreateGoroutine` | Membuat goroutine sederhana dengan keyword `go` |
| `TestManyGoroutine` | Menjalankan 100.000 goroutine sekaligus untuk menunjukkan ringannya goroutine |

### 2. Channel — [channel_test.go](channel_test.go)

Mekanisme komunikasi dan sinkronisasi antar goroutine.

| Test | Penjelasan |
|------|------------|
| `TestCreateChannel` | Mengirim & menerima data melalui channel |
| `TestCreatAsParameter` | Mengirim channel sebagai parameter fungsi |
| `TestRangeChannel` | Membaca data channel menggunakan `range` hingga channel ditutup |

Konsep tambahan:
- **Channel In** (`chan<- string`) — channel yang hanya bisa menerima/mengirim data masuk.
- **Channel Out** (`<-chan string`) — channel yang hanya bisa mengeluarkan data.

### 3. Context — [context_test.go](context_test.go)

Pengendalian lifecycle goroutine menggunakan `context`.

| Test | Penjelasan |
|------|------------|
| `TestContext` | Membuat context dasar (`Background` & `TODO`) |
| `TestContextWithValue` | Menyimpan dan mengambil nilai dari context |
| `TestContextWithCancel` | Menghentikan goroutine secara manual dengan `cancel()` |
| `TestContextWithTimeOut` | Menghentikan goroutine otomatis setelah timeout |
| `TestContextWithTimeDeadline` | Menghentikan goroutine pada deadline tertentu |

## Cara Menjalankan

Jalankan seluruh test:

```bash
go test -v ./...
```

Jalankan test tertentu:

```bash
go test -v -run TestRangeChannel
```

Jalankan satu file saja:

```bash
go test -v -run TestCreateChannel ./channel_test.go
```

> Catatan: beberapa test menggunakan `time.Sleep` untuk simulasi proses, sehingga eksekusi bisa memakan beberapa detik.

## Author

**Rafi Zimraan Arjuna Wijaya**
