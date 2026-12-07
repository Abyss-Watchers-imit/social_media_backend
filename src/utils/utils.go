package utils

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func MarshalEncode(w http.ResponseWriter, status int, payload any, msg ...string) {
	if len(msg) > 0 {
		payload = map[string]string{"message": msg[0]}
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Failed encoding JSON: %v", err)
		http.Error(w, "Failed encoding JSON", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(data)
}

// Add "os" and "path/filepath" to your imports in main.go
func SpaHandler(staticPath, indexPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(staticPath, r.URL.Path)
		fi, err := os.Stat(path)
		if os.IsNotExist(err) || fi.IsDir() {
			http.ServeFile(w, r, filepath.Join(staticPath, indexPath))
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.FileServer(http.Dir(staticPath)).ServeHTTP(w, r)
	}
}
