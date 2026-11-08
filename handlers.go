package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

func (env *Env) MakePost(w http.ResponseWriter, r *http.Request) {
	var post Post

	ctx := r.Context()

	json.NewDecoder(r.Body).Decode(&post)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	responcePayload := struct {
		PostId  int    `json:"post_id"`
		Author  string `json:"author"`
		Content string `json:"content"`
	}{
		PostId:  post.PostId,
		Author:  post.Author,
		Content: post.Content,
	}

	err := json.NewEncoder(w).Encode(responcePayload)

	if err != nil {
		http.Error(w, "Failed encoding json", http.StatusInternalServerError)
		return
	}

	query := `
		INSERT INTO posts (postid, author, content) 
		VALUES ($1, $2, $3);
	`
	_, err = env.Conn.Exec(ctx, query, post.PostId, post.Author, post.Content)
	if err != nil {
		fmt.Println("failed to insert post: %w", err)
	}
}

func (env *Env) LikePost(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	postID := vars["id"]

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := fmt.Sprintf("{'post_liked_id':%s}", postID)
	w.Write([]byte(response))
}

func (env *Env) GetFeed(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	query := "SELECT postid, author, content FROM posts ORDER BY postid DESC"

	rows, err := env.Conn.Query(ctx, query)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var feed []Post

	for rows.Next() {
		var p Post
		err := rows.Scan(&p.PostId, &p.Author, &p.Content)
		if err != nil {
			http.Error(w, "Error scanning rows", http.StatusInternalServerError)
			return
		}
		feed = append(feed, p)
	}

	if err = rows.Err(); err != nil {
		http.Error(w, "Row iteration error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(feed)
	if err != nil {
		http.Error(w, "Failed encoding posts", http.StatusInternalServerError)
	}
}
