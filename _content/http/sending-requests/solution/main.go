package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"
)

// Note is one entry in the notes service.
type Note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

// maxForm is the largest login form the service reads, in bytes.
const maxForm = 1 << 10

// tokenHandler answers POST /token. The request body is a form with the fields
// user and password; the answer is JSON, {"token": "..."}.
//
//	400 Bad Request when the form does not parse or is over maxForm bytes
//	401 Unauthorized when the body does not hold the right user and password
//
// Fields in the URL's query do not count.
func tokenHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxForm)

	if err := r.ParseForm(); err != nil {
		http.Error(w, "malformed form", http.StatusBadRequest)
		return
	}

	// PostForm holds the fields of the body; Form would add those of the query.
	user, password := r.PostForm.Get("user"), r.PostForm.Get("password")

	if user != "ann" || password != "p&ss=w+rd" {
		http.Error(w, "wrong user or password", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, `{"token": "t0ken"}`)
}

// API is a client for the notes service.
type API struct {
	Client  *http.Client
	BaseURL string // without a slash at the end
	Token   string // set by Login, sent by Add and Find as "Authorization: Bearer TOKEN"
}

// Login sends user and password to POST /token as a form in the request body
// and keeps the token from the answer.
func (a *API) Login(ctx context.Context, user, password string) error {
	form := url.Values{"user": {user}, "password": {password}}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.BaseURL+"/token", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var answer struct {
		Token string `json:"token"`
	}
	if err := a.do(req, http.StatusOK, &answer); err != nil {
		return err
	}

	a.Token = answer.Token

	return nil
}

// Add creates a note with POST /notes and returns it as the service stored it.
// The request body is JSON, {"text": "..."}.
func (a *API) Add(ctx context.Context, text string) (Note, error) {
	body, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return Note{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.BaseURL+"/notes", bytes.NewReader(body))
	if err != nil {
		return Note{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.Token)

	var n Note
	err = a.do(req, http.StatusCreated, &n)

	return n, err
}

// Find returns the notes that contain text, with GET /notes?contains=TEXT.
func (a *API) Find(ctx context.Context, text string) ([]Note, error) {
	query := url.Values{"contains": {text}}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.BaseURL+"/notes?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+a.Token)

	var notes []Note
	err = a.do(req, http.StatusOK, &notes)

	return notes, err
}

// do sends req and decodes the JSON answer into out. A status other than want
// is an error. It closes the response body in every case.
func (a *API) do(req *http.Request, want int, out any) error {
	resp, err := a.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != want {
		return fmt.Errorf("%s %s: %s", req.Method, req.URL.Path, resp.Status)
	}

	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

func main() {
	srv := httptest.NewServer(new(service).routes())
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	api := &API{Client: srv.Client(), BaseURL: srv.URL}
	fmt.Println("Login:", api.Login(ctx, "ann", "p&ss=w+rd"))

	for _, text := range []string{`call "Bob"`, "rock & roll", "rock climbing"} {
		n, err := api.Add(ctx, text)
		fmt.Printf("Add: %+v %v\n", n, err)
	}

	notes, err := api.Find(ctx, "rock & roll")
	fmt.Printf("Find: %+v %v\n", notes, err)
}
