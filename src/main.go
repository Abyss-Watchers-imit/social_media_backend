package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	PORT = ":8080"
)

type Env struct {
	Conn *pgxpool.Pool
}

type Post struct {
	PostId  int    `json:"post_id"`
	Author  string `json:"author"`
	Content string `json:"content"`
	Likes   int    `json:"likes"`
}

func main() {

	dbConn, err := est_conn()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Database connection failed: %v\n", err)
		os.Exit(1)
	}
	defer dbConn.Close()

	env := &Env{Conn: dbConn}

	r := mux.NewRouter()
	r.Use(corsMiddleware)

	r.HandleFunc("/register", env.Register).Methods("POST", "OPTIONS")
	r.HandleFunc("/login", env.Login).Methods("POST", "OPTIONS")
	r.HandleFunc("/posts", env.MakePost).Methods("POST")
	r.HandleFunc("/posts/{id}/like", env.LikePost).Methods("POST")
	r.HandleFunc("/feed", env.GetFeed).Methods("GET")

	r.Handle("/me", jwtMiddleware(http.HandlerFunc(env.GetMe))).Methods("GET", "OPTIONS")

	r.PathPrefix("/").HandlerFunc(spaHandler("./static", "index.html"))

	fmt.Println("Server listening on", PORT)
	http.ListenAndServe(PORT, r)
}
