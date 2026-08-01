package main

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"time"

	"calculator-api/internal/handler"
	"calculator-api/internal/web"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/calculate", handler.Recover(handler.Calculate))
	mux.HandleFunc("GET /api/healthz", handler.Recover(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}))

	// Serve the embedded frontend. The API routes are registered first, so
	// they take precedence over the catch-all static handler.
	dist, _ := fs.Sub(web.Dist, "dist")
	mux.Handle("/", http.FileServer(http.FS(dist)))

	fmt.Println("calculator server listening on :8080")

	// Timeouts defend against slow-client attacks (e.g. Slowloris) and
	// ensure stuck connections are reaped rather than exhausting FDs.
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
