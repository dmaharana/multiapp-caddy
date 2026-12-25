package main

import (
	"flag"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"time"
)

func newHandler(message string) http.Handler {
	body := fmt.Appendf(nil, "<!doctype html><html><head><meta charset=\"utf-8\"><title>Message</title></head><body><p>%s</p></body></html>\n", html.EscapeString(message))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	})
	return mux
}

func main() {
	port := flag.Int("port", 8080, "port to listen on (1-65535)")
	message := flag.String("message", "Hello, World!", "message to display")
	flag.Parse()

	if *port < 1 || *port > 65535 {
		fmt.Fprintf(os.Stderr, "invalid port %d: must be between 1 and 65535\n", *port)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", *port),
		Handler:           newHandler(*message),
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Printf("Serving on http://localhost:%d\n", *port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
