package handlers

import (
	"net/http"
	"twitter/utils"
)

func (h *Handler) GetFeed(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	query := "SELECT postid, author, content, image_url, likes FROM posts ORDER BY postid DESC"

	rows, err := h.Conn.Query(ctx, query)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	feed := make([]utils.Post, 0)

	for rows.Next() {
		var p utils.Post
		err := rows.Scan(&p.PostId, &p.Author, &p.Content, &p.ImageURL, &p.Likes)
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

	utils.MarshalEncode(w, http.StatusOK, feed)
}
