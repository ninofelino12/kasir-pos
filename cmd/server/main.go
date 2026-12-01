package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	h "kasir/api"
)

func main() {
	if v := os.Getenv("DATABASE_URL"); v == "" {
		if f, err := os.ReadFile(".env"); err == nil {
			for _, line := range strings.Split(string(f), "\n") {
				if strings.HasPrefix(line, "DATABASE_URL=") {
					if val := strings.TrimPrefix(line, "DATABASE_URL="); val != "" {
						os.Setenv("DATABASE_URL", val)
					}
				}
			}
		}
	}

	http.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/api")
		if r.URL.Path == "" {
			r.URL.Path = "/"
		}
		h.Handler(w, r)
	})
	http.HandleFunc("/", h.Handler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server berjalan di http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
