// Command status is a small HTTP server. GET / answers "status: ok", followed by
// the tenant the request is for when its host names one, and GET /healthz
// answers "ok". It listens on the port in PORT, 8080 by default.
package main

import (
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// newMux returns the server's handlers.
func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if tenant := tenantOf(r.Host); tenant != "" {
			writeText(w, "status: ok (tenant: "+tenant+")\n")
			return
		}
		writeText(w, "status: ok\n")
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeText(w, "ok\n")
	})
	mux.HandleFunc("GET /db", dbCheck)
	return mux
}

// tenantOf returns the tenant a request's host names, or "" when it names
// none. The host, without its port and lower-cased, names a tenant when it has
// at least three labels, the first is made of lower-case letters and digits
// and begins with a letter, and the second begins with "pilot-"; the tenant is
// the first label.
func tenantOf(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	labels := strings.Split(strings.ToLower(host), ".")
	if len(labels) < 3 || !strings.HasPrefix(labels[1], "pilot-") {
		return ""
	}
	tenant := labels[0]
	if tenant == "" || tenant[0] < 'a' || tenant[0] > 'z' {
		return ""
	}
	for i := 1; i < len(tenant); i++ {
		c := tenant[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') {
			return ""
		}
	}
	return tenant
}

func writeText(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if _, err := io.WriteString(w, body); err != nil {
		log.Printf("write response: %v", err)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           newMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
