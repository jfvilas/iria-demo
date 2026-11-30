package main

import (
	"fmt"
	"math/rand"
	"time"
)

/*
	Profile "shop-scenarios", for log scenarios: a small, steady set of messages at a regular rate, so a baseline of
	it is clean. Each message has its own period; the loop ticks every second.

	  user <id> logged in              every 2 s
	  order <id> placed                every 3 s
	  job <id> finished in <n> ms      every 5 s    (v1 only: v2 no longer says it)
	  backup completed in <n> s        every 60 s   (mode backup-stops: never)
	  ERROR payment <id> declined      every 60 s   (mode error-storm: 5 a second)

	Variant v2 is "the new version": it says two things v1 never said and stops saying one.
*/
func runShopScenarios(control *Control, rng *rand.Rand, variant string) {
	id := 5000
	for tick := 1; ; tick++ {
		mode := control.Mode()
		id++
		if tick%2 == 0 {
			logLine("INFO", fmt.Sprintf("user %d logged in", 1000+rng.Intn(9000)))
		}
		if tick%3 == 0 {
			if variant == "v2" {
				logLine("INFO", fmt.Sprintf("order %d placed via checkout-v2", id))
			} else {
				logLine("INFO", fmt.Sprintf("order %d placed", id))
			}
		}
		if tick%5 == 0 {
			if variant == "v2" {
				logLine("INFO", fmt.Sprintf("recommendation engine scored %d items", 20+rng.Intn(80)))
			} else {
				logLine("INFO", fmt.Sprintf("job %d finished in %d ms", id, 40+rng.Intn(200)))
			}
		}
		if tick%60 == 0 && mode != ModeBackupStops {
			logLine("INFO", fmt.Sprintf("backup completed in %d s", 20+rng.Intn(20)))
		}
		if mode == ModeErrorStorm {
			for i := 0; i < 5; i++ {
				logLine("ERROR", fmt.Sprintf("payment %d declined by gateway", id*10+i))
			}
		} else if tick%60 == 30 {
			logLine("ERROR", fmt.Sprintf("payment %d declined by gateway", id))
		}
		time.Sleep(time.Second)
	}
}
