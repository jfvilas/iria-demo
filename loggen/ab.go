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
	messages of the steady log (1 to len(steadyMessages)), spread evenly, LOGGEN_RATE lines a second in all
	(1 to 100). Both read the same values, so A and B say the same things at the same rate.

	Variant "canary" is the new version, with three differences an A/B tells apart:

	  ERROR checkout-v2 failed to reserve stock: timeout after <n> ms    10 % of its lines     (only in B)
	  the first message                                                  never                 (only in A)
	  the second message                                                 three times as often  (its share grows)

	With a single message there is nothing to drop: the canary only adds the error and triples it.
*/

const abMaxRate = 100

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
func abWeights(messages int, canary bool) []int {
	weights := make([]int, messages)
	for i := range weights {
		weights[i] = 1
	}
	if !canary {
		return weights
	}
	if messages == 1 {
		weights[0] = 3
		return weights
	}
	weights[0] = 0
	weights[1] = 3
	return weights
}

func runAb(rng *rand.Rand, variant string) {
	messages := envInt("LOGGEN_MESSAGES", 50, 1, len(steadyMessages))
	rate := envInt("LOGGEN_RATE", 10, 1, abMaxRate)
	canary := variant == "canary"

	// the round: each message as many times as its weight, so a turn of the round is one line
	round := []int{}
	for i, w := range abWeights(messages, canary) {
		for k := 0; k < w; k++ {
			round = append(round, i)
		}
	}
	id := 5000
	turn := 0
	interval := time.Second / time.Duration(rate)
	for {
		id++
		// the canary's error: one line in ten of what it writes
		if canary && rng.Intn(10) == 0 {
			logLine("ERROR", fmt.Sprintf("checkout-v2 failed to reserve stock: timeout after %d ms", 800+rng.Intn(2200)))
		} else {
			m := steadyMessages[round[turn%len(round)]]
			turn++
			logLine(m.level, m.text(rng, id))
		}
		time.Sleep(interval)
	}
}
