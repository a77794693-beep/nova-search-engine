package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/http"
	"time"
)

const sessionCookieName = "nova_session"

func generateSessionToken() (string, error) {
	token := make([]byte, 32)

	if _, err := rand.Read(token); err != nil {
		return "", err
	}

	return hex.EncodeToString(token), nil
}

func hashSessionToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func createSession(db *sql.DB, userID int64, w http.ResponseWriter, r *http.Request) error {
	token, err := generateSessionToken()
	if err != nil {
		return err
	}

	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	tokenHash := hashSessionToken(token)

	_, err = db.Exec(
		"INSERT INTO sessions (user_id, token_hash, expires_at) VALUES (?, ?, ?)",
		userID,
		tokenHash,
		expiresAt,
	)
	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})

	return nil
}

func deleteSession(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookieName)
	if err == nil {
		_, _ = db.Exec(
			"DELETE FROM sessions WHERE token_hash = ?",
			hashSessionToken(cookie.Value),
		)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}

func getSessionUserID(db *sql.DB, r *http.Request) (int64, error) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return 0, err
	}

	var userID int64

	err = db.QueryRow(`
		SELECT user_id
		FROM sessions
		WHERE token_hash = ?
		AND expires_at > ?
	`, hashSessionToken(cookie.Value), time.Now()).Scan(&userID)

	return userID, err
}
