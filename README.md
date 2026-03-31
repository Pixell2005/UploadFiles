# File Upload Handler - Go

Program sederhana untuk upload file menggunakan Go standard library (`net/http`).

## Fitur

- Upload file via form HTML atau Postman
- Nama file otomatis diberi timestamp agar tidak tertimpa
- Lihat daftar file yang sudah diupload
- Hapus file
- Tampilan web UI

## Struktur Project

```
file-upload/
├── main.go
├── go.mod
├── routes/
│   └── web.go
├── handlers/
│   ├── upload.go   → POST /upload
│   ├── list.go     → GET  /files
│   ├── delete.go   → DELETE /delete?filename=
│   └── form.go     → GET  /
└── uploads/        → folder penyimpanan file (auto dibuat)
```

## Cara Menjalankan

```bash
go run main.go
```

Server berjalan di `http://localhost:8080`

## Endpoints

| Method | Endpoint | Keterangan |
|--------|----------|------------|
| GET | `/` | Halaman HTML form upload |
| POST | `/upload` | Upload file (multipart/form-data, field: `file`) |
| GET | `/files` | Daftar semua file terupload |
| DELETE | `/delete?filename=namafile` | Hapus file |

## Contoh Request via Postman

**Upload File:**
```
POST http://localhost:8080/upload
Body → form-data → key: file, value: [pilih file]
```

**Contoh Response:**
```json
{
  "code": 200,
  "message": "File berhasil diupload",
  "filename": "foto_1718000000000000000.jpg",
  "size_bytes": 204800
}
```

**List Files:**
```
GET http://localhost:8080/files
```

**Delete File:**
```
DELETE http://localhost:8080/delete?filename=foto_1718000000000000000.jpg
```
