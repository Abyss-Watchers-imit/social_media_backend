package authe

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
	"twitter/utils"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	*utils.Env
}

type User struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	AvatarURL *string `json:"avatar"`
	Bio       *string `json:"bio,omitempty"`
}

func generateJWT(userID int) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(7 * 24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.MarshalEncode(w, http.StatusBadRequest, nil, "Неверный формат запроса")
		return
	}

	// email to lower case untold practise
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Name = strings.TrimSpace(req.Name)

	if req.Name == "" || req.Email == "" || len(req.Password) < 6 {
		utils.MarshalEncode(w, http.StatusBadRequest, nil, "Заполните все поля (пароль минимум 6 символов)")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	var user User

	query :=
		`	
		INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING userid, name, email, avatar_url;
		`

	err = h.Conn.QueryRow(r.Context(), query, req.Name, req.Email, string(hash)).
		Scan(&user.ID, &user.Name, &user.Email, &user.AvatarURL)

	if err != nil {
		utils.MarshalEncode(w, http.StatusConflict, nil, "Неверный email или пароль")
		return
	}

	token, err := generateJWT(user.ID)
	if err != nil {
		http.Error(w, "Failed to generate", http.StatusInternalServerError)
		return
	}

	utils.MarshalEncode(w, http.StatusCreated, map[string]any{
		"token": token,
		"user":  user,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.MarshalEncode(w, http.StatusBadRequest, nil, "Неверный формат запроса")
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	var user User
	var password_hash string

	query := `
		SELECT userid, name, email, avatar_url, password_hash
		FROM users
		WHERE email = $1;
	`

	err := h.Conn.QueryRow(r.Context(), query, req.Email).
		Scan(&user.ID, &user.Name, &user.Email, &user.AvatarURL, &password_hash)

	if err != nil {
		utils.MarshalEncode(w, http.StatusUnauthorized, nil, "Неверный email или пароль")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(password_hash), []byte(req.Password)); err != nil {
		utils.MarshalEncode(w, http.StatusUnauthorized, nil, "Неверный email или пароль")
		return
	}

	token, err := generateJWT(user.ID)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	utils.MarshalEncode(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  user,
	})

}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDKey).(int)
	if !ok {
		http.Error(w, "Unathorized", http.StatusUnauthorized)
		return
	}

	var user User
	query := `
		SELECT userid, name, email, avatar_url, bio
		FROM users
		WHERE userid = $1;
	`
	err := h.Conn.QueryRow(r.Context(), query, userID).
		Scan(&user.ID, &user.Name, &user.Email, &user.AvatarURL, &user.Bio)

	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	utils.MarshalEncode(w, http.StatusOK, user)

}
