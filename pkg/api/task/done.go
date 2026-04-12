package api

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"time"

	"github.com/err0x01/go_final_project/internal/task"
	"github.com/err0x01/go_final_project/pkg/db"
	"github.com/golang-jwt/jwt/v5"
)

func DoneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "not specified id"})
		return
	}

	t, err := db.GetTsk(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "task not found"})
		return
	}

	if t.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	} else {
		now := time.Now().Truncate(24 * time.Hour)
		nextDate, err := task.NextDate(now, t.Date, t.Repeat)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}

		t.Date = nextDate
		err = db.UpdateTask(t)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{})
}

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) > 0 {
			cookie, err := r.Cookie("token")
			if err != nil {
				http.Error(w, "authentication required", http.StatusUnauthorized)
				return
			}

			claims := &Claims{}
			token, err := jwt.ParseWithClaims(cookie.Value, claims, func(t *jwt.Token) (interface{}, error) {
				return []byte(pass), nil
			})

			if err != nil || !token.Valid {
				http.Error(w, "authentication required", http.StatusUnauthorized)
				return
			}
			hash := sha256.Sum256([]byte(pass))
			if claims.PasswordHash != hex.EncodeToString(hash[:]) {
				http.Error(w, "aAuthentication required", http.StatusUnauthorized)
				return
			}
		}
		next(w, r)
	}
}
