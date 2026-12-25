package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

const formType = "application/x-www-form-urlencoded"

func TestTokenHandler(t *testing.T) {
	good := url.Values{"user": {"ann"}, "password": {"p&ss=w+rd"}}.Encode()

	tests := []struct {
		name       string
		target     string
		body       string
		wantStatus int
		hint       string
	}{
		{name: "right fields", target: "/token", body: good, wantStatus: http.StatusOK},
		{name: "wrong password", target: "/token", body: "user=ann&password=guess", wantStatus: http.StatusUnauthorized},
		{name: "empty body", target: "/token", body: "", wantStatus: http.StatusUnauthorized},
		{
			name: "fields in the query", target: "/token?" + good, body: "", wantStatus: http.StatusUnauthorized,
			hint: "r.FormValue and r.Form also read the query; r.PostForm and r.PostFormValue read only the body",
		},
		{
			name: "broken escape", target: "/token", body: good + "&lang=%zz", wantStatus: http.StatusBadRequest,
			hint: "call r.ParseForm yourself and check its error; FormValue and PostFormValue drop it",
		},
		{
			name: "form too large", target: "/token", body: good + "&pad=" + strings.Repeat("x", 2*maxForm), wantStatus: http.StatusBadRequest,
			hint: "ParseForm returns the error of MaxBytesReader; check it",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, tt.target, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", formType)

			rec := httptest.NewRecorder()
			tokenHandler(rec, req)

			if rec.Code != tt.wantStatus {
				msg := fmt.Sprintf("POST %s with the form %.60q: status %d; want %d", tt.target, tt.body, rec.Code, tt.wantStatus)
				if tt.hint != "" {
					msg += ". Hint: " + tt.hint
				}

				t.Error(msg)
			}
		})
	}
}

// request is what the fake server received.
type request struct {
	method, path, query, contentType, auth, body string
}

// fakeAPI returns an API whose requests go to a server that records each one
// and gives a fixed answer.
func fakeAPI(t *testing.T, status int, answer string) (*API, *request) {
	t.Helper()

	got := new(request)
	srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*got = request{
			method: r.Method, path: r.URL.Path, query: r.URL.RawQuery,
			contentType: r.Header.Get("Content-Type"), auth: r.Header.Get("Authorization"), body: string(body),
		}

		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	client := srv.Client() // sets srv.URL

	return &API{Client: client, BaseURL: srv.URL}, got
}

// checkLine compares the method and the path of a request.
func checkLine(t *testing.T, call string, got *request, method, path string) {
	t.Helper()

	if got.method != method || got.path != path {
		t.Errorf("%s sent %q %q; want %s %s", call, got.method, got.path, method, path)
	}
}

func TestLogin(t *testing.T) {
	const password = "50% off & more=better+cheaper"

	call := `Login(ctx, "bob", "` + password + `")`
	api, got := fakeAPI(t, http.StatusOK, `{"token": "abc"}`)

	if err := api.Login(t.Context(), "bob", password); err != nil {
		t.Fatalf("%s returned the error %q; want nil. Send the fields in the body, encoded by url.Values.", call, err)
	}

	checkLine(t, call, got, "POST", "/token")

	if got.query != "" {
		t.Errorf("%s put %q into the URL; servers log URLs, so send the fields in the body", call, got.query)
	}

	if got.contentType != formType {
		t.Errorf("%s sent Content-Type %q; want %q. ParseForm on the server ignores a body of any other type.", call, got.contentType, formType)
	}

	form, err := url.ParseQuery(got.body)
	if err != nil || form.Get("user") != "bob" || form.Get("password") != password {
		t.Errorf("%s sent the body %q, which the server reads as %v (error %v); build it with url.Values and Encode", call, got.body, form, err)
	}

	if api.Token != "abc" {
		t.Errorf("after %s answered with the token abc, Token is %q", call, api.Token)
	}
}

func TestAdd(t *testing.T) {
	const text = "say \"hi\" \\ bye\a" // \a is valid in a Go string and not in JSON

	call := fmt.Sprintf("Add(ctx, %q)", text)
	api, got := fakeAPI(t, http.StatusCreated, `{"id": 7, "text": "stored"}`)
	api.Token = "abc"

	n, err := api.Add(t.Context(), text)
	if err != nil {
		t.Fatalf("%s returned the error %q; want nil", call, err)
	}

	if want := (Note{ID: 7, Text: "stored"}); n != want {
		t.Errorf("%s = %+v; want the note from the answer, %+v", call, n, want)
	}

	checkLine(t, call, got, "POST", "/notes")

	if got.contentType != "application/json" {
		t.Errorf("%s sent Content-Type %q; want application/json", call, got.contentType)
	}

	if got.auth != "Bearer abc" {
		t.Errorf("%s sent Authorization %q; want %q", call, got.auth, "Bearer abc")
	}

	var sent map[string]any
	if err := json.Unmarshal([]byte(got.body), &sent); err != nil {
		t.Fatalf("%s sent the body %q, which is not JSON: %v. Build it with json.Marshal.", call, got.body, err)
	}

	if sent["text"] != text {
		t.Errorf("%s sent the body %q; want the field text to hold the text", call, got.body)
	}
}

func TestFind(t *testing.T) {
	for _, text := range []string{"milk", "rock & roll", "1+1=2", "50% #off?"} {
		t.Run(text, func(t *testing.T) {
			call := "Find(ctx, `" + text + "`)"
			api, got := fakeAPI(t, http.StatusOK, `[{"id": 1, "text": "a"}, {"id": 2, "text": "b"}]`)
			api.Token = "abc"

			notes, err := api.Find(t.Context(), text)
			if err != nil {
				t.Fatalf("%s returned the error %q; want nil. The text needs escaping before it goes into the URL.", call, err)
			}

			if want := []Note{{ID: 1, Text: "a"}, {ID: 2, Text: "b"}}; !slices.Equal(notes, want) {
				t.Errorf("%s = %+v; want the notes from the answer, %+v", call, notes, want)
			}

			checkLine(t, call, got, "GET", "/notes")

			query, err := url.ParseQuery(got.query)
			if err != nil || query.Get("contains") != text {
				t.Errorf("%s sent the query %q, which the server reads as contains=%q; escape the text with url.Values and Encode, or url.QueryEscape",
					call, got.query, query.Get("contains"))
			}

			if got.auth != "Bearer abc" {
				t.Errorf("%s sent Authorization %q; want %q", call, got.auth, "Bearer abc")
			}
		})
	}
}

// Each method must pass its context to the request.
func TestCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	api, _ := fakeAPI(t, http.StatusOK, `{}`)

	calls := []struct {
		name string
		call func() error
	}{
		{"Login", func() error { return api.Login(ctx, "ann", "secret") }},
		{"Add", func() error { _, err := api.Add(ctx, "milk"); return err }},
		{"Find", func() error { _, err := api.Find(ctx, "milk"); return err }},
	}

	for _, c := range calls {
		if err := c.call(); !errors.Is(err, context.Canceled) {
			t.Errorf("%s with a canceled context returned %v; want context.Canceled. "+
				"Build the request with http.NewRequestWithContext; client.Post and client.PostForm take no context.", c.name, err)
		}
	}
}

func TestErrorStatus(t *testing.T) {
	api, _ := fakeAPI(t, http.StatusInternalServerError, `{"token": "abc"}`)

	if err := api.Login(t.Context(), "ann", "secret"); err == nil || api.Token != "" {
		t.Errorf("Login against a server that answers 500 returned %v and left Token %q; want an error and no token", err, api.Token)
	}

	if _, err := api.Add(t.Context(), "milk"); err == nil {
		t.Error("Add against a server that answers 500 returned no error")
	}

	if _, err := api.Find(t.Context(), "milk"); err == nil {
		t.Error("Find against a server that answers 500 returned no error")
	}
}
