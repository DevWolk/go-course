package main

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"
)

// bank keeps the sessions of the users who are logged in.
type bank struct {
	mu       sync.Mutex
	sessions map[string]string // session ID to user name
}

// login starts a session and hands its ID to the browser in a cookie. A real
// login checks a password first.
func (b *bank) login(w http.ResponseWriter, r *http.Request) {
	id := rand.Text() // random, so nobody can guess the ID of another user

	b.mu.Lock()
	b.sessions[id] = r.PostFormValue("user")
	b.mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    id,
		Path:     "/",
		MaxAge:   int((12 * time.Hour).Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

// transfer changes something, so it must know which user is asking.
func (b *bank) transfer(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err != nil {
		http.Error(w, "log in first", http.StatusUnauthorized)
		return
	}

	b.mu.Lock()
	user, ok := b.sessions[cookie.Value]
	b.mu.Unlock()

	if !ok {
		http.Error(w, "log in first", http.StatusUnauthorized)
		return
	}

	fmt.Fprintln(w, "transfer by", user)
}

func main() {
	b := &bank{sessions: map[string]string{}}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", b.login)
	mux.HandleFunc("POST /transfer", b.transfer)

	h := http.NewCrossOriginProtection().Handler(mux)

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("user=ann"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	res := rec.Result()
	fmt.Println("Set-Cookie:", res.Header.Get("Set-Cookie"))
	fmt.Println()

	session := res.Cookies()[0]

	// A browser adds Sec-Fetch-Site on its own; a page cannot change it.
	for _, tt := range []struct {
		from   string // value of Sec-Fetch-Site; "" for a program that is not a browser
		cookie bool
	}{
		{from: "same-origin", cookie: true},
		{from: "same-origin"},
		{from: "cross-site", cookie: true},
		{from: "", cookie: true},
	} {
		req := httptest.NewRequest(http.MethodPost, "/transfer", nil)
		if tt.from != "" {
			req.Header.Set("Sec-Fetch-Site", tt.from)
		}

		if tt.cookie {
			req.AddCookie(session)
		}

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		fmt.Printf("Sec-Fetch-Site %-13q cookie %-5v -> %d %s", tt.from, tt.cookie, rec.Code, rec.Body)
	}
}
