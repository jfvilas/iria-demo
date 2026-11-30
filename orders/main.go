package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

// version is stamped by the build (-ldflags "-X main.version=v1").
var version = "dev"

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)
	log.Printf("orders %s starting", version)

	cfg := loadConfig()
	log.Printf("configuration loaded: currency %s, discount agreements for %d regions", cfg.Currency, len(cfg.Discounts))

	go serveHealth(":8080")

	interval := 20 * time.Second
	if v := os.Getenv("SETTLEMENT_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			interval = d
		}
	}
	log.Printf("settlement job every %s", interval)

	settlement := &Settlement{cfg: cfg}
	feed := &Feed{}
	ticker := time.NewTicker(interval)
	for range ticker.C {
		settlement.Run(feed.Batch(5))
	}
}

// serveHealth answers the probes: the process is up.
func serveHealth(addr string) {
	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	log.Fatal(http.ListenAndServe(addr, nil))
}
