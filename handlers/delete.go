package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

// DeleteFile handles DELETE /delete?filename=namafile.ext
// Response: JSON { code, message }
func DeleteFile(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodDelete {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{Code: 405, Message: "Method not allowed"}
		jsonData, _ := json.Marshal(res)
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write(jsonData)
		return
	}

	filename := r.URL.Query().Get("filename")
	if filename == "" {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{Code: 400, Message: "Parameter 'filename' wajib diisi"}
		jsonData, _ := json.Marshal(res)
		w.WriteHeader(http.StatusBadRequest)
		w.Write(jsonData)
		return
	}

	// Keamanan: pastikan tidak ada path traversal (../../etc)
	cleanName := filepath.Base(filename)
	filePath := filepath.Join(uploadDir, cleanName)

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{Code: 404, Message: "File tidak ditemukan"}
		jsonData, _ := json.Marshal(res)
		w.WriteHeader(http.StatusNotFound)
		w.Write(jsonData)
		return
	}

	if err := os.Remove(filePath); err != nil {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{Code: 500, Message: "Gagal menghapus file"}
		jsonData, _ := json.Marshal(res)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(jsonData)
		return
	}

	res := struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{Code: 200, Message: fmt.Sprintf("File '%s' berhasil dihapus", cleanName)}

	jsonData, err := json.Marshal(res)
	w.Write(jsonData)
	if err != nil {
		fmt.Println(err)
		return
	}
}
