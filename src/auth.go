package main

import (
	"net/http"
)

type User struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	AvatarURL *string `json:"avatar"`
	Bio       *string `json:"bio,omitempty"`
}

func generateJWT(userID int) (string, error) {

}

func (env *Env) Register(w http.ResponseWriter, r *http.Request) {

}

func (env *Env) Login(w http.ResponseWriter, r *http.Request) {

}

func (env *Env) GetMe(w http.ResponseWriter, r *http.Request) {

}
