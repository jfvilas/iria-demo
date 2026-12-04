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
	log.Printf("liabilities %s starting", version)

	ledger := NewLedger(seedAccounts(), seedLoans())
	ledger.Load()
	log.Printf("ledger loaded: %d open accounts, %d loans, %.2f EUR outstanding", len(ledger.accounts), len(ledger.loans), ledger.Outstanding())

	http.HandleFunc("/liabilities", func(w http.ResponseWriter, r *http.Request) {
		account, ok := ledger.accounts[r.URL.Query().Get("account")]
		if !ok {
			http.Error(w, "unknown account", http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(account)
	})
	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
