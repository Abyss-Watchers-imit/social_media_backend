package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func (env *Env) UploadImage(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		marshal_encode(w, http.StatusBadRequest, nil, "File too big or wrong format")
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		marshal_encode(w, http.StatusBadRequest, nil, "Field image is missing")
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
	default:
		marshal_encode(w, http.StatusBadRequest, nil, "Supported formats are jpg, jpeg, png, gif, webp")
		return
	}

	if err := os.Mkdir("./uploads", os.ModePerm); err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	dstPath := filepath.Join("./uploads", filename)

	dst, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "Failed to write file", http.StatusInternalServerError)
		return
	}

	marshal_encode(w, http.StatusCreated, map[string]string{
		"image_url": "/uploads/" + filename,
	})
}
