package routes

import (
	"fileupload/handlers"
	"net/http"
)

func RegisterRoutes() {
	http.HandleFunc("/", handlers.FormPage)
	http.HandleFunc("/upload", handlers.UploadFile)
	http.HandleFunc("/files", handlers.ListFiles)
	http.HandleFunc("/delete", handlers.DeleteFile)
	http.ListenAndServe(":8080", nil)
}
