package main

import (
	"fmt"
	"math/rand"
	"time"
)

/*
	Profile "shop", for log analysis: the log of a web shop, healthy with its usual noise. In mode "incident" a
	database incident unfolds with one cause behind many lines: the pool runs out, orders time out, they are
	retried, payments are aborted and the circuit breaker opens. Each round adds a few healthy lines too, as a real
	log would.
*/
func runShop(control *Control, rng *rand.Rand) {
	order := 9300
	for {
		order++
		user := 1000 + rng.Intn(9000)
		healthy := []string{
			fmt.Sprintf("INFO|GET /api/products 200 %dms", 8+rng.Intn(30)),
			fmt.Sprintf("INFO|user %d logged in", user),
			fmt.Sprintf("INFO|order %d placed: %d items, %.2f EUR", order, 1+rng.Intn(4), 10+rng.Float64()*190),
			fmt.Sprintf("INFO|payment %d authorized by gateway in %dms", order, 120+rng.Intn(200)),
			fmt.Sprintf("DEBUG|cache hit ratio %.2f", 0.85+rng.Float64()*0.13),
		}
		if rng.Intn(10) == 0 {
			healthy = append(healthy, fmt.Sprintf("WARN|slow query on product listing: %dms", 600+rng.Intn(500)))
		}
		if control.Mode() == ModeIncident {
			healthy = healthy[:2]
			healthy = append(healthy,
				fmt.Sprintf("WARN|db pool exhausted: waiting for a connection (active=20/20, waiting=%d)", 5+rng.Intn(30)),
				fmt.Sprintf("ERROR|order %d failed: timeout after 3000ms acquiring a connection to orders-db:5432", order),
				fmt.Sprintf("WARN|retrying order %d (attempt %d/3)", order, 2+rng.Intn(2)),
				fmt.Sprintf("ERROR|payment for order %d aborted: the order was not persisted", order),
			)
			if rng.Intn(3) == 0 {
				healthy = append(healthy, "ERROR|circuit breaker 'orders-db' OPEN after 5 consecutive failures")
			}
		}
		for _, line := range healthy {
			emit(line)
			time.Sleep(time.Duration(80+rng.Intn(120)) * time.Millisecond)
		}
		time.Sleep(time.Duration(300+rng.Intn(400)) * time.Millisecond)
	}
}

// emit writes "LEVEL|message" as a log line.
func emit(line string) {
	for i := 0; i < len(line); i++ {
		if line[i] == '|' {
			logLine(line[:i], line[i+1:])
			return
		}
	}
	logLine("INFO", line)
}
