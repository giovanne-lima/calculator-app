package main

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"

	"calculator-api/internal/handler"
	"calculator-api/internal/web"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/calculate", handler.Calculate)
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	// Serve the embedded frontend. The API routes are registered first, so
	// they take precedence over the catch-all static handler.
	dist, _ := fs.Sub(web.Dist, "dist")
	mux.Handle("/", http.FileServer(http.FS(dist)))

	fmt.Println("calculator server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
