package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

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

	api := r.PathPrefix("/api").Subrouter()

	api.HandleFunc("/register", env.Register).Methods("POST", "OPTIONS")
	api.HandleFunc("/login", env.Login).Methods("POST", "OPTIONS")
	api.HandleFunc("/feed", env.GetFeed).Methods("GET", "OPTIONS")

	auth := api.NewRoute().Subrouter()
	auth.Use(jwtMiddleware)
	auth.HandleFunc("/me", env.GetMe).Methods("GET", "OPTIONS")
	auth.HandleFunc("/posts", env.MakePost).Methods("POST", "OPTIONS")
	auth.HandleFunc("/posts/{id}/like", env.LikePost).Methods("POST", "OPTIONS")
	auth.HandleFunc("/upload/", env.UploadImage).Methods("POST", "OPTIONS")

	r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))
	r.PathPrefix("/").HandlerFunc(spaHandler("./static", "index.html"))

	fmt.Println("Server listening on", PORT)
	http.ListenAndServe(PORT, r)
}
