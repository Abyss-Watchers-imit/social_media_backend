package handlers

import (
	"net/http"
	"strconv"
	"twitter/authe"
	"twitter/utils"

	"github.com/gorilla/mux"
)

func (h *Handler) LikePost(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(authe.UserIDKey).(int)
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

	tx, err := h.Conn.Begin(ctx)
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

	utils.MarshalEncode(w, http.StatusOK, map[string]int{
		"post_liked_id": postId,
		"likes":         updated_likes,
	})
}
