package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

/*
	Profile "scale" (v5), for an A/B with many pods and many different messages. Every pod writes the first
	LOGGEN_MESSAGES of scaleMaxMessages generated messages (1 to 5000), taking turns evenly, at a rate it picks
	at random when it starts, between LOGGEN_RATE_MIN and LOGGEN_RATE_MAX lines a second (1 to 500): the pods of
	one Deployment share their environment, so each one draws its own. Variant "canary" has the differences of
	profile "ab" (LOGGEN_CANARY_*).

	The messages are always the same: message n is the same sentence in A, in B and in every pod. And they are
	DIFFERENT for a template miner, which merges two lines of the same length when they share enough words in
	the same places (Montag: half of them), or when they differ in a single place. So message n is built like
	this:

	  - its length is 4 + n % 9 words (4 to 12): lines of different lengths are never compared;
	  - inside its length, j = n / 9 is the pair (a, b) = (j % 29, j / 29), and the word in position i is word
	    (a + b·i) mod 29 of the list of that position. Two different pairs are two different lines of the
	    plane mod 29, and two lines meet in one point at most: two messages of the same length share ONE word in
	    the same place at most, and differ in all the others.

	9 lengths × 29 × 29 = 7569 messages fit; 5000 are used. The words have no digits (a miner masks those), and
	each line ends with a number (#<n>), as a real log has values.
*/

const (
	scaleMaxMessages = 5000
	scaleMaxRate     = 500
	scaleMinWords    = 4
	scaleLengths     = 9
	scaleField       = 29 // a prime: the lines of the plane mod 29 meet in one point at most
)

// One list per position, scaleField words each, none with a digit.
var scaleWords = [scaleMinWords + scaleLengths - 1][scaleField]string{
	{"gateway", "catalog", "checkout", "billing", "ledger", "inventory", "shipping", "warehouse", "pricing", "search",
		"session", "identity", "profile", "cart", "wishlist", "review", "coupon", "loyalty", "invoice", "refund",
		"payout", "scheduler", "notifier", "mailer", "exporter", "importer", "indexer", "recommender", "auditor"},
	{"accepted", "rejected", "deferred", "queued", "cached", "evicted", "refreshed", "merged", "split", "archived",
		"restored", "validated", "normalized", "enriched", "signed", "verified", "throttled", "retried", "skipped", "rebuilt",
		"compacted", "flushed", "loaded", "unloaded", "pinned", "released", "scored", "tagged", "routed"},
	{"request", "batch", "record", "snapshot", "token", "cursor", "segment", "payload", "manifest", "partition",
		"ticket", "voucher", "bundle", "envelope", "digest", "lease", "quota", "window", "shard", "replica",
		"channel", "stream", "entry", "frame", "chunk", "slot", "lock", "page", "view"},
	{"quickly", "lazily", "eagerly", "silently", "partially", "fully", "again", "early", "late", "locally",
		"remotely", "safely", "twice", "once", "upstream", "downstream", "inline", "offline", "online", "async",
		"sync", "manually", "automatically", "gracefully", "abruptly", "briefly", "steadily", "rarely", "promptly"},
	{"for", "after", "before", "during", "via", "from", "into", "toward", "under", "over",
		"beyond", "within", "without", "across", "behind", "beside", "near", "past", "per", "despite",
		"around", "through", "onto", "upon", "amid", "along", "against", "among", "besides"},
	{"tenant", "region", "zone", "cluster", "node", "pool", "tier", "lane", "queue", "topic",
		"bucket", "vault", "realm", "domain", "cohort", "fleet", "rack", "cell", "mesh", "edge",
		"core", "hub", "spoke", "branch", "store", "depot", "market", "campus", "harbor"},
	{"stale", "fresh", "cold", "warm", "hot", "primary", "secondary", "backup", "shadow", "legacy",
		"modern", "nightly", "hourly", "daily", "weekly", "pending", "active", "idle", "frozen", "sealed",
		"open", "closed", "draft", "final", "partial", "empty", "full", "dirty", "clean"},
	{"policy", "rule", "schema", "contract", "mapping", "template", "filter", "index", "journal", "registry",
		"catalogue", "roster", "agenda", "matrix", "graph", "tree", "table", "column", "row", "field",
		"label", "annotation", "selector", "binding", "route", "path", "prefix", "suffix", "pattern"},
	{"while", "because", "unless", "until", "since", "although", "whereas", "once", "so", "then",
		"meanwhile", "otherwise", "hence", "thus", "still", "yet", "anyway", "instead", "likewise", "also",
		"besides", "therefore", "moreover", "however", "indeed", "namely", "finally", "lastly", "first"},
	{"operator", "customer", "merchant", "courier", "auditor", "admin", "guest", "member", "partner", "vendor",
		"carrier", "supplier", "reseller", "agent", "broker", "clerk", "manager", "reviewer", "owner", "viewer",
		"editor", "tester", "builder", "runner", "watcher", "keeper", "planner", "tracker", "sender"},
	{"requested", "allowed", "denied", "expected", "observed", "reported", "measured", "estimated", "declared", "assumed",
		"predicted", "confirmed", "disputed", "ignored", "noted", "flagged", "approved", "revoked", "granted", "claimed",
		"logged", "counted", "sampled", "rounded", "capped", "padded", "trimmed", "hashed", "salted"},
	{"north", "south", "east", "west", "inner", "outer", "upper", "lower", "left", "right",
		"front", "rear", "middle", "central", "remote", "local", "global", "public", "private", "shared",
		"single", "double", "triple", "minor", "major", "spare", "main", "extra", "other"},
}

// The level of message n: mostly INFO, some DEBUG, a few WARN; never ERROR (the canary's error is the only one).
func scaleLevel(n int) string {
	switch n % 10 {
	case 0:
		return "WARN"
	case 1, 2, 3:
		return "DEBUG"
	default:
		return "INFO"
	}
}

// The words of message n (0 ≤ n < 7569).
func scaleWordsOf(n int) []string {
	length := scaleMinWords + n%scaleLengths
	j := n / scaleLengths
	a, b := j%scaleField, j/scaleField
	words := make([]string, length)
	for i := range words {
		words[i] = scaleWords[i][(a+b*i)%scaleField]
	}
	return words
}

func scaleText(n int) string { return strings.Join(scaleWordsOf(n), " ") }

func runScale(rng *rand.Rand, variant string) {
	messages := envInt("LOGGEN_MESSAGES", 1000, 1, scaleMaxMessages)
	lo := envFloat("LOGGEN_RATE_MIN", 1, 1, scaleMaxRate)
	hi := envFloat("LOGGEN_RATE_MAX", lo, 1, scaleMaxRate)
	if hi < lo {
		hi = lo
	}
	// this pod's rate: drawn once, when it starts
	rate := lo + rng.Float64()*(hi-lo)
	canary := variant == "canary"
	errorPct, drop, triple := 0, false, false
	if canary {
		errorPct = envInt("LOGGEN_CANARY_ERROR_PCT", 10, 0, 100)
		drop = envInt("LOGGEN_CANARY_DROP", 1, 0, 1) == 1
		triple = envInt("LOGGEN_CANARY_TRIPLE", 1, 0, 1) == 1
	}

	texts := make([]string, messages)
	for i := range texts {
		texts[i] = scaleText(i)
	}
	round := []int{}
	for i, w := range abWeights(messages, drop, triple) {
		for k := 0; k < w; k++ {
			round = append(round, i)
		}
	}
	// each pod starts at its own turn of the round, so hundreds of pods do not all say the same at once
	turn := rng.Intn(len(round))
	interval := time.Duration(float64(time.Second) / rate)
	// a deadline, not a sleep after each line: at 500 a second, the time to write would slow the rate down
	next := time.Now()
	for {
		if rng.Intn(100) < errorPct {
			logLine("ERROR", fmt.Sprintf("checkout-v2 failed to reserve stock: timeout after %d ms", 800+rng.Intn(2200)))
		} else {
			m := round[turn%len(round)]
			turn++
			logLine(scaleLevel(m), fmt.Sprintf("%s #%d", texts[m], rng.Intn(1000000)))
		}
		next = next.Add(interval)
		if wait := time.Until(next); wait > 0 {
			time.Sleep(wait)
		} else if wait < -time.Second {
			// far behind (the node was busy): do not burst to catch up
			next = time.Now()
		}
	}
}
