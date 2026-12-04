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
	log.Printf("login %s starting", version)

	sessions := NewSessions(seedUsers())
	log.Printf("login ready: %d customers can sign in", len(sessions.users))

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var req struct{ User, Password string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		token, err := sessions.SignIn(req.User, req.Password)
		if err != nil {
			log.Printf("sign-in refused for %s: %v", req.User, err)
			http.Error(w, "wrong user or password", http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"token": token})
	})
	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
