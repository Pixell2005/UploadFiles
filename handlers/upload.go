package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const uploadDir = "./uploads"

// UploadFile handles POST /upload
// Request: multipart/form-data with field "file"
// Response: JSON { code, message, filename }
func UploadFile(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{Code: 405, Message: "Method not allowed"}
		jsonData, _ := json.Marshal(res)
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write(jsonData)
		return
	}

	// Maksimal ukuran file 10MB
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{Code: 400, Message: "File terlalu besar atau format tidak valid"}
		jsonData, _ := json.Marshal(res)
		w.WriteHeader(http.StatusBadRequest)
		w.Write(jsonData)
		return
	}

	// Ambil file dari form field "file"
	file, handler, err := r.FormFile("file")
	if err != nil {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{Code: 400, Message: "Gagal membaca file. Pastikan field bernama 'file'"}
		jsonData, _ := json.Marshal(res)
		w.WriteHeader(http.StatusBadRequest)
		w.Write(jsonData)
		return
	}
	defer file.Close()

	// Buat folder uploads jika belum ada
	if err = os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{Code: 500, Message: "Gagal membuat direktori upload"}
		jsonData, _ := json.Marshal(res)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(jsonData)
		return
	}

	// Buat nama file unik dengan timestamp agar tidak tertimpa
	ext := filepath.Ext(handler.Filename)
	originalName := handler.Filename[:len(handler.Filename)-len(ext)]
	newFilename := fmt.Sprintf("%s_%d%s", originalName, time.Now().UnixNano(), ext)
	savePath := filepath.Join(uploadDir, newFilename)

	// Buat file tujuan
	dst, err := os.Create(savePath)
	if err != nil {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{Code: 500, Message: "Gagal menyimpan file"}
		jsonData, _ := json.Marshal(res)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(jsonData)
		return
	}
	defer dst.Close()

	// Salin isi file ke tujuan
	if _, err = io.Copy(dst, file); err != nil {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{Code: 500, Message: "Gagal menyalin isi file"}
		jsonData, _ := json.Marshal(res)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(jsonData)
		return
	}

	res := struct {
		Code     int    `json:"code"`
		Message  string `json:"message"`
		Filename string `json:"filename"`
		Size     int64  `json:"size_bytes"`
	}{
		Code:     200,
		Message:  "File berhasil diupload",
		Filename: newFilename,
		Size:     handler.Size,
	}

	jsonData, err := json.Marshal(res)
	w.Write(jsonData)
	if err != nil {
		fmt.Println(err)
		return
	}
}
