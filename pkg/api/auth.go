package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
)

const tokenDuration = 8 * time.Hour

type signInRequest struct {
	Password string `json:"password"`
}

type tokenPayload struct {
	Hash string `json:"hash"`
	Exp  int64  `json:"exp"`
}

// auth пропускает запрос только при валидной cookie token, если включён TODO_PASSWORD.
func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		password := os.Getenv("TODO_PASSWORD")
		if password == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil || !validateToken(cookie.Value, password) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "authentication required",
			})
			return
		}

		next(w, r)
	}
}

// signInHandler проверяет пароль и выдаёт JWT-подобный токен для cookie token.
func signInHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "метод не поддерживается",
		})
		return
	}

	password := os.Getenv("TODO_PASSWORD")
	if password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "аутентификация отключена",
		})
		return
	}

	defer r.Body.Close()

	var req signInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	if req.Password != password {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "неверный пароль",
		})
		return
	}

	token, err := makeToken(password)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"token": token,
	})
}

func makeToken(password string) (string, error) {
	header := `{"alg":"HS256","typ":"JWT"}`
	payloadData, err := json.Marshal(tokenPayload{
		Hash: passwordHash(password),
		Exp:  time.Now().Add(tokenDuration).Unix(),
	})
	if err != nil {
		return "", err
	}

	encodedHeader := base64.RawURLEncoding.EncodeToString([]byte(header))
	encodedPayload := base64.RawURLEncoding.EncodeToString(payloadData)
	message := encodedHeader + "." + encodedPayload
	signature := sign(message, password)

	return message + "." + signature, nil
}

func validateToken(token string, password string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}

	message := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(parts[2]), []byte(sign(message, password))) {
		return false
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}

	var payload tokenPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return false
	}

	if payload.Hash != passwordHash(password) {
		return false
	}

	if payload.Exp < time.Now().Unix() {
		return false
	}

	return true
}

func sign(message string, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(message))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func passwordHash(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}
