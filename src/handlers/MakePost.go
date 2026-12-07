package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"twitter/utils"
)

func (h *Handler) MakePost(w http.ResponseWriter, r *http.Request) {
	var post utils.Post
	ctx := r.Context()

	//json decoding
	err := json.NewDecoder(r.Body).Decode(&post)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	//DB query
	query := `
		INSERT INTO posts (author, content, image_url) 
		VALUES ($1, $2, $3)
		RETURNING postid;
	`
	err = h.Conn.QueryRow(ctx, query, post.Author, post.Content, post.ImageURL).Scan(&post.PostId)
	if err != nil {
		fmt.Printf("failed to insert post: %v\n", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	utils.MarshalEncode(w, http.StatusCreated, post)
}
