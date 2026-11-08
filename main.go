package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
)

const (
	PORT = ":8080"
)

type Env struct {
	Conn *pgx.Conn
}

type Post struct {
	PostId  int
	Author  string
	Content string
}

func main() {

	dbConn, err := est_conn()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Database connection failed: %v\n", err)
		os.Exit(1)
	}
	defer dbConn.Close(context.Background())

	env := &Env{Conn: dbConn}

	r := mux.NewRouter()

	r.HandleFunc("/posts", env.MakePost).Methods("POST")
	r.HandleFunc("/posts/{id}/like", env.LikePost).Methods("POST")
	r.HandleFunc("/feed", env.GetFeed).Methods("GET")

	http.ListenAndServe(PORT, r)
}
