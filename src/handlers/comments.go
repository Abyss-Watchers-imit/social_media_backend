package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
	"twitter/authe"
	"twitter/utils"

	"github.com/gorilla/mux"
)

func (h *Handler) AddComment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	postID, err := strconv.Atoi(vars["id"])
	if err != nil {
		utils.MarshalEncode(w, http.StatusBadRequest, nil, "Wrong post ID")
		return
	}

	userID, ok := r.Context().Value(authe.UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Content) == "" {
		utils.MarshalEncode(w, http.StatusBadRequest, nil, "Comment can't be empty")
		return
	}

	ctx := r.Context()

	var authorName string
	query := `
		SELECT name FROM users WHERE userid = $1;
	`
	if err := h.Conn.QueryRow(ctx, query, userID).Scan(&authorName); err != nil {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

	var comment utils.Comment
	var createdAt time.Time

	query = `
		INSERT INTO comments (postid, author, content)
		VALUES ($1, $2, $3)
		RETURNING commentid, postid, author, content, created_at;
	`
	err = h.Conn.QueryRow(ctx, query, postID, authorName, strings.TrimSpace(req.Content)).
		Scan(&comment.CommentID, &comment.PostID, &comment.Author, &comment.Content, &createdAt)

	if err != nil {
		utils.MarshalEncode(w, http.StatusNotFound, nil, "Post not found")
		return
	}

	comment.CreatedAt = createdAt.Format(time.RFC3339)
	utils.MarshalEncode(w, http.StatusCreated, comment)

}
