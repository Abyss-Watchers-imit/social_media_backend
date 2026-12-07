package utils

import "github.com/jackc/pgx/v5/pgxpool"

const (
	PORT = ":8080"
)

type Env struct {
	Conn *pgxpool.Pool
}

type Comment struct {
	CommentID int    `json:"comment_id"`
	PostID    int    `json:"post_id"`
	Author    string `json:"author"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

type Post struct {
	PostId   int       `json:"post_id"`
	Author   string    `json:"author"`
	Content  string    `json:"content"`
	ImageURL *string   `json:"image_url"`
	Likes    int       `json:"likes"`
	LikedBy  []string  `json:"likedBy"`
	Comments []Comment `json:"comments"`
}
