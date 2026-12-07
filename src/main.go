package main

import (
	"fmt"
	"net/http"
	"os"
	"twitter/authe"
	"twitter/database"
	"twitter/handlers"
	"twitter/utils"

	"github.com/gorilla/mux"
)

func main() {

	dbConn, err := database.Est_conn()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Database connection failed: %v\n", err)
		os.Exit(1)
	}
	defer dbConn.Close()

	env := &utils.Env{Conn: dbConn}

	authH := &authe.Handler{Env: env}
	postH := &handlers.Handler{Env: env}

	r := mux.NewRouter()
	r.Use(handlers.CorsMiddleware)

	api := r.PathPrefix("/api").Subrouter()

	api.HandleFunc("/register", authH.Register).Methods("POST", "OPTIONS")
	api.HandleFunc("/login", authH.Login).Methods("POST", "OPTIONS")
	api.HandleFunc("/feed", postH.GetFeed).Methods("GET", "OPTIONS")

	auth := api.NewRoute().Subrouter()
	auth.Use(authe.JwtMiddleware)
	auth.HandleFunc("/me", authH.GetMe).Methods("GET", "OPTIONS")
	auth.HandleFunc("/posts", postH.MakePost).Methods("POST", "OPTIONS")
	auth.HandleFunc("/posts/{id}/like", postH.LikePost).Methods("POST", "OPTIONS")
	auth.HandleFunc("/upload", postH.UploadImage).Methods("POST", "OPTIONS")
	auth.HandleFunc("/posts/{id}/comments", postH.AddComment).Methods("POST", "OPTIONS")

	r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))
	r.PathPrefix("/").HandlerFunc(utils.SpaHandler("./static", "index.html"))

	fmt.Println("Server listening on", utils.PORT)
	http.ListenAndServe(utils.PORT, r)
}
