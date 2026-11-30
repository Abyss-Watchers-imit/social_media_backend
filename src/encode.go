package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func marshal_encode(w http.ResponseWriter, status int, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Failed encoding posts: %v", err)
		http.Error(w, "Failed encoding posts", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(data)
}
