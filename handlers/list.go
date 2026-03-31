package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

// ListFiles handles GET /files
// Response: JSON { code, message, files: [] }
func ListFiles(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	entries, err := os.ReadDir(uploadDir)
	if err != nil {
		if os.IsNotExist(err) {
			res := struct {
				Code    int      `json:"code"`
				Message string   `json:"message"`
				Files   []string `json:"files"`
			}{Code: 200, Message: "Belum ada file yang diupload", Files: []string{}}
			jsonData, _ := json.Marshal(res)
			w.Write(jsonData)
			return
		}
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{Code: 500, Message: "Gagal membaca direktori"}
		jsonData, _ := json.Marshal(res)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(jsonData)
		return
	}

	type FileInfo struct {
		Filename string `json:"filename"`
		Size     int64  `json:"size_bytes"`
	}

	var files []FileInfo
	for _, entry := range entries {
		if !entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				continue
			}
			files = append(files, FileInfo{
				Filename: entry.Name(),
				Size:     info.Size(),
			})
		}
	}

	if files == nil {
		files = []FileInfo{}
	}

	res := struct {
		Code    int        `json:"code"`
		Message string     `json:"message"`
		Files   []FileInfo `json:"files"`
	}{Code: 200, Message: "Success", Files: files}

	jsonData, err := json.Marshal(res)
	w.Write(jsonData)
	if err != nil {
		fmt.Println(err)
		return
	}
}
