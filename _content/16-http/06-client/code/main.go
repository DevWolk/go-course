package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

// maxResponse is the largest response body FetchUser reads, in bytes.
const maxResponse = 1 << 20

// User is what the users service returns.
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// StatusError reports a response whose status code is not 200 OK.
type StatusError struct {
	Code int
	URL  string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("GET %s: %d %s", e.URL, e.Code, http.StatusText(e.Code))
}

// FetchUser gets baseURL + "/users/{id}" with client and decodes the user.
//
// The request carries ctx, so cancelling ctx stops it. A status other than
// 200 is a *StatusError. At most maxResponse bytes of the body are read, and
// the body is always closed.
func FetchUser(ctx context.Context, client *http.Client, baseURL string, id int) (User, error) {
	url := fmt.Sprintf("%s/users/%d", baseURL, id)

	// TODO: build the request with ctx, close the body, check the status
	// code and limit how much of the body is read.
	resp, err := client.Get(url)
	if err != nil {
		return User{}, err
	}

	var u User
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return User{}, fmt.Errorf("decode user %d: %w", id, err)
	}

	return u, nil
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/1", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, `{"id": 1, "name": "Ann"}`)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := &http.Client{Timeout: 5 * time.Second}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	for _, id := range []int{1, 2} {
		u, err := FetchUser(ctx, client, srv.URL, id)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}

		fmt.Printf("user %d: %+v\n", id, u)
	}
}
