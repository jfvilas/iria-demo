package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"
)

/*
	Profile "ab", for an A/B comparison of a stable version and its canary. It writes the first LOGGEN_MESSAGES
	messages of abMessages (the 112 steady ones and the 88 of more.go: 1 to 200), spread evenly, LOGGEN_RATE lines
	a second in all (0.1 to 100, decimals allowed: a canary with little traffic writes less than one a second).

	Variant "canary" is the new version, with up to three differences an A/B tells apart:

	  ERROR checkout-v2 failed to reserve stock: timeout after <n> ms    LOGGEN_CANARY_ERROR_PCT % of its lines (only in B)
	  the first message                                                  never, if LOGGEN_CANARY_DROP=1         (only in A)
	  the second message                                                 three times, if LOGGEN_CANARY_TRIPLE=1 (its share grows)

	Without those variables the canary has the three: 10 %, drop and triple (as in v3). With a single message there
	is nothing to drop: the canary triples that one.
*/

const abMaxRate = 100

var abMessages = append(append([]steady{}, steadyMessages...), moreMessages...)

func envFloat(name string, fallback, min, max float64) float64 {
	v, err := strconv.ParseFloat(os.Getenv(name), 64)
	if err != nil {
		return fallback
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func envInt(name string, fallback, min, max int) int {
	v, err := strconv.Atoi(os.Getenv(name))
	if err != nil {
		return fallback
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// abWeights: how many turns each message gets in a round. 0 = it never comes.
func abWeights(messages int, drop, triple bool) []int {
	weights := make([]int, messages)
	for i := range weights {
		weights[i] = 1
	}
	if messages == 1 {
		if triple {
			weights[0] = 3
		}
		return weights
	}
	if drop {
		weights[0] = 0
	}
	if triple {
		weights[1] = 3
	}
	return weights
}

func runAb(rng *rand.Rand, variant string) {
	messages := envInt("LOGGEN_MESSAGES", 50, 1, len(abMessages))
	rate := envFloat("LOGGEN_RATE", 10, 0.1, abMaxRate)
	canary := variant == "canary"
	errorPct, drop, triple := 0, false, false
	if canary {
		errorPct = envInt("LOGGEN_CANARY_ERROR_PCT", 10, 0, 100)
		drop = envInt("LOGGEN_CANARY_DROP", 1, 0, 1) == 1
		triple = envInt("LOGGEN_CANARY_TRIPLE", 1, 0, 1) == 1
	}

	// the round: each message as many times as its weight, so a turn of the round is one line
	round := []int{}
	for i, w := range abWeights(messages, drop, triple) {
		for k := 0; k < w; k++ {
			round = append(round, i)
		}
	}
	id := 5000
	turn := 0
	interval := time.Duration(float64(time.Second) / rate)
	for {
		id++
		// the canary's error: errorPct of the lines it writes
		if rng.Intn(100) < errorPct {
			logLine("ERROR", fmt.Sprintf("checkout-v2 failed to reserve stock: timeout after %d ms", 800+rng.Intn(2200)))
		} else {
			m := abMessages[round[turn%len(round)]]
			turn++
			logLine(m.level, m.text(rng, id))
		}
		time.Sleep(interval)
	}
}
