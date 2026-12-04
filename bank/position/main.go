package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// version is stamped by the build (-ldflags "-X main.version=v1").
var version = "dev"

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)
	log.Printf("position %s starting", version)

	book := NewBook(seedHoldings())
	log.Printf("positions ready: %d customers, %.2f EUR held", len(book.byAccount), book.Total())

	http.HandleFunc("/position", func(w http.ResponseWriter, r *http.Request) {
		position, ok := book.Position(r.URL.Query().Get("account"))
		if !ok {
			http.Error(w, "unknown account", http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(position)
	})
	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
