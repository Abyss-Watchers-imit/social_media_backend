package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func (env *Env) MakePost(w http.ResponseWriter, r *http.Request) {
	var post Post
	ctx := r.Context()

	//json decoding
	err := json.NewDecoder(r.Body).Decode(&post)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	//DB query
	query := `
		INSERT INTO posts (author, content) 
		VALUES ($1, $2)
		RETURNING postid;
	`
	err = env.Conn.QueryRow(ctx, query, post.Author, post.Content).Scan(&post.PostId)
	if err != nil {
		fmt.Printf("failed to insert post: %v\n", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	marshal_encode(w, http.StatusCreated, post)
}

func (env *Env) LikePost(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var updated_likes int
	vars := mux.Vars(r)
	postId, err := strconv.Atoi(vars["id"])

	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	tx, err := env.Conn.Begin(ctx)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	query := `
		DELETE FROM post_likes WHERE postid = $1 AND userid = $2
	`

	tag, err := tx.Exec(ctx, query, postId, userID)
	if err != nil {
		http.Error(w, "Databse error", http.StatusInternalServerError)
		return
	}

	delta := -1
	query = `
		INSERT INTO post_likes (postid, userid) VALUES ($1, $2)
	`
	if tag.RowsAffected() == 0 {

		_, err = tx.Exec(ctx, query, postId, userID)
		if err != nil {
			http.Error(w, "Post or User not found", http.StatusNotFound)
			return
		}
		delta = 1
	}

	//DB query
	query = `
		UPDATE posts 
		SET likes = likes + $1 
		WHERE postid = $2 
		RETURNING likes;
	`
	err = tx.QueryRow(ctx, query, delta, postId).Scan(&updated_likes)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	err = tx.Commit(ctx)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	marshal_encode(w, http.StatusOK, map[string]int{
		"post_liked_id": postId,
		"likes":         updated_likes,
	})
}

func (env *Env) GetFeed(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	query := "SELECT postid, author, content, likes FROM posts ORDER BY postid DESC"

	rows, err := env.Conn.Query(ctx, query)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	feed := make([]Post, 0)

	for rows.Next() {
		var p Post
		err := rows.Scan(&p.PostId, &p.Author, &p.Content, &p.Likes)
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

	marshal_encode(w, http.StatusOK, feed)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
