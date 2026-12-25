package web

import (
	"net"
	"net/http"
	"strings"
)

// guardHost rejects requests whose Host is not a loopback name of the port
// the server listens on, which defeats DNS rebinding.
func guardHost(listenAddr string, next http.Handler) http.Handler {
	host, port, _ := net.SplitHostPort(listenAddr)

	names := []string{"127.0.0.1", "localhost", "[::1]"}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		names = append(names, strings.TrimSuffix(net.JoinHostPort(ip.String(), port), ":"+port))
	}

	allowed := map[string]bool{}

	for _, name := range names {
		allowed[name+":"+port] = true
		if port == "80" {
			allowed[name] = true // browsers leave out the default port
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allowed[strings.ToLower(r.Host)] {
			http.Error(w, "unknown host", http.StatusMisdirectedRequest)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}
