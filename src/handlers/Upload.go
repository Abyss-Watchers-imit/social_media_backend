package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"twitter/utils"
)

func (h *Handler) UploadImage(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		utils.MarshalEncode(w, http.StatusBadRequest, nil, "File too big or wrong format")
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		utils.MarshalEncode(w, http.StatusBadRequest, nil, "Field image is missing")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext == "" {
		switch header.Header.Get("Content-Type") {
		case "image/jpeg":
			ext = ".jpg"
		case "image/png":
			ext = ".png"
		case "image/gif":
			ext = ".gif"
		case "image/webp":
			ext = ".webp"
		}
	}

	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
	default:
		utils.MarshalEncode(w, http.StatusBadRequest, nil, "Поддерживаются только jpg, png, gif, webp")
		return
	}

	if err := os.MkdirAll("./uploads", os.ModePerm); err != nil {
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

	utils.MarshalEncode(w, http.StatusCreated, map[string]string{
		"image_url": "/uploads/" + filename,
	})
}
