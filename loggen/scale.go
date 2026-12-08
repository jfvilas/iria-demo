package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"time"
)

/*
	Profile "scale" (v5, messages of v7), for an A/B with many pods and many different messages, as close to a real
	application's log as a generator can be. Every pod writes the first LOGGEN_MESSAGES of scaleMaxMessages generated
	messages (1 to 5000) at a rate it picks at random when it starts, between LOGGEN_RATE_MIN and LOGGEN_RATE_MAX lines
	a second (1 to 500): the pods of one Deployment share their environment, so each one draws its own. Variant
	"canary" has the differences of profile "ab" (LOGGEN_CANARY_*): it drops message 0, triples message 1 and adds an
	error.

	HOW OFTEN (v7). A real log is a few messages said all the time and a long tail said now and then: message i weighs
	1 / (i + 1) (Zipf), and every line is drawn at random with those weights. The weights are the same in every pod, A
	and B, so the share of each message is the same on both sides, which is what an A/B compares. With 1000 messages
	the first ten are about 40 % of the log and the last ones come a few times a minute. Message 1 weighs half of
	message 0, so a canary that drops 0 and triples 1 keeps the share of all the others.

	WHAT (v6). Message n is always the same sentence, in A, in B and in every pod, 20 to 25 words and 100 to 200
	characters: a sentence of 18 words, 0 to 5 key=word fields and two values that change in every line (v7: a
	latency, a user, an address, a span…), as in

	  ledger cached the token for auditor in node inner after hot mapping move and observed the odd counter
	  phase=done tier=steel mode=bulk cause=drift span=2c1426 cart=c16444

	And the messages are DIFFERENT for a template miner, which masks the values (any token with a digit, an address,
	a number) and merges two lines of the same length when they share enough words in the same places (Montag: half
	of them), or when they differ in a single place. So message n is built like this:

	  - the sentence has 6 fixed words (the, for, in…), then come n % 6 fields and the two values: 20 to 25 words,
	    and lines of different lengths are never compared;
	  - j = n % 841 is the pair (a, b) = (j % 29, j / 29): 6 and 841 have no common factor, so every n below 5046 is a
	    different length and pair, and two messages in a row differ in both. The word in the i-th varying place is
	    word (a + b·i) mod 29 of the list of that place. Two different pairs are two different lines of the plane
	    mod 29, and two lines meet in one point at most: two messages of the same length share the fixed words, ONE
	    more word and the masked key of an address (ip=<*>) at most, under half of their tokens.

	The words have no digits (a miner masks those); every value always masks the same way, whatever it says, so a
	message is one template however many lines it has. The test checks both with Montag's masks.
*/

const (
	scaleMaxMessages = 5000
	scaleMaxRate     = 500
	scaleLengths     = 6  // 0 to 5 fields: 20 to 25 words
	scaleField       = 29 // a prime: the lines of the plane mod 29 meet in one point at most
)

type scaleList = [scaleField]string

// A place of the message: a fixed word, or one of a list (in a field, key=word).
type scaleSlot struct {
	fixed string
	key   string
	words *scaleList
}

var (
	scaleServices = scaleList{"gateway", "catalog", "checkout", "billing", "ledger", "stock", "shipping", "storage", "pricing", "search",
		"session", "identity", "profile", "cart", "wishlist", "review", "coupon", "loyalty", "invoice", "refund",
		"payout", "cron", "notifier", "mailer", "exporter", "importer", "indexer", "ranker", "auditor"}
	scaleVerbs = scaleList{"accepted", "rejected", "deferred", "queued", "cached", "evicted", "renewed", "merged", "split", "archived",
		"restored", "checked", "sorted", "enriched", "signed", "verified", "slowed", "retried", "skipped", "rebuilt",
		"packed", "flushed", "loaded", "unloaded", "pinned", "released", "scored", "tagged", "routed"}
	scaleObjects = scaleList{"request", "batch", "record", "snapshot", "token", "cursor", "segment", "payload", "plan", "block",
		"ticket", "voucher", "bundle", "packet", "digest", "lease", "quota", "window", "shard", "replica",
		"channel", "stream", "entry", "frame", "chunk", "slot", "lock", "page", "view"}
	scaleActors = scaleList{"operator", "customer", "merchant", "courier", "auditor", "admin", "guest", "member", "partner", "vendor",
		"carrier", "supplier", "reseller", "agent", "broker", "clerk", "manager", "reviewer", "owner", "viewer",
		"editor", "tester", "builder", "runner", "watcher", "keeper", "planner", "tracker", "sender"}
	scaleAreas = scaleList{"tenant", "region", "zone", "cluster", "node", "pool", "tier", "lane", "queue", "topic",
		"bucket", "vault", "realm", "domain", "cohort", "fleet", "rack", "cell", "mesh", "edge",
		"core", "hub", "spoke", "branch", "store", "depot", "market", "campus", "harbor"}
	scaleSides = scaleList{"north", "south", "east", "west", "inner", "outer", "upper", "lower", "left", "right",
		"front", "rear", "middle", "central", "remote", "local", "global", "public", "private", "shared",
		"single", "double", "triple", "minor", "major", "spare", "main", "extra", "other"}
	scaleStates = scaleList{"stale", "fresh", "cold", "warm", "hot", "primary", "standby", "backup", "shadow", "legacy",
		"modern", "nightly", "hourly", "daily", "weekly", "pending", "active", "idle", "frozen", "sealed",
		"open", "closed", "draft", "final", "partial", "empty", "full", "dirty", "clean"}
	scaleThings = scaleList{"policy", "rule", "schema", "deal", "mapping", "layout", "filter", "index", "journal", "set",
		"listing", "roster", "agenda", "matrix", "graph", "tree", "table", "column", "row", "field",
		"label", "note", "query", "binding", "route", "path", "prefix", "suffix", "pattern"}
	scaleChecks = scaleList{"check", "lookup", "refresh", "rollout", "move", "backup", "restore", "greeting", "renewal", "rotation",
		"upgrade", "reindex", "spread", "failover", "cleanup", "warmup", "probe", "audit", "replay", "export",
		"import", "resync", "scan", "merge", "drain", "resize", "reload", "commit", "purge"}
	scaleDeeds = scaleList{"asked", "allowed", "denied", "expected", "observed", "reported", "measured", "guessed", "declared", "assumed",
		"forecast", "affirmed", "disputed", "ignored", "noted", "flagged", "approved", "revoked", "granted", "claimed",
		"logged", "counted", "sampled", "rounded", "capped", "padded", "trimmed", "hashed", "salted"}
	scaleKinds = scaleList{"small", "large", "late", "early", "odd", "even", "new", "old", "last", "next",
		"prior", "whole", "half", "raw", "plain", "signed", "unsigned", "sorted", "unsorted", "nested",
		"flat", "local", "remote", "cached", "expired", "valid", "invalid", "orphan", "stuck"}
	scaleParts = scaleList{"header", "footer", "offset", "marker", "counter", "buffer", "handle", "socket", "thread", "worker",
		"job", "task", "event", "message", "order", "item", "asset", "report", "metric", "sample",
		"trace", "span", "alert", "notice", "receipt", "invoice", "parcel", "credit", "debit"}

	scalePhases = scaleList{"pending", "running", "waiting", "ready", "done", "failed", "paused", "queued", "boot", "close",
		"drain", "parked", "held", "armed", "idle", "busy", "warm", "cold", "hot", "spare",
		"live", "dead", "fresh", "stale", "open", "shut", "ack", "nack", "wait"}
	scaleTiers = scaleList{"gold", "silver", "bronze", "iron", "steel", "copper", "tin", "lead", "basic", "plus",
		"pro", "max", "lite", "core", "edge", "free", "paid", "trial", "team", "solo",
		"micro", "mini", "macro", "mega", "giga", "tera", "nano", "pico", "femto"}
	scaleModes = scaleList{"sync", "async", "batch", "stream", "bulk", "lazy", "eager", "strict", "loose", "safe",
		"fast", "slow", "dry", "wet", "manual", "auto", "push", "pull", "poll", "hybrid",
		"shadow", "mirror", "proxy", "direct", "relay", "cache", "bypass", "replay", "audit"}
	scaleCauses = scaleList{"quota", "limit", "retry", "config", "drift", "skew", "lag", "load", "spike", "burst",
		"churn", "leak", "lock", "race", "split", "stale", "clock", "dns", "cert", "token",
		"auth", "acl", "schema", "size", "disk", "heap", "cpu", "net", "none"}
	scaleOwners = scaleList{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel", "india", "juliet",
		"kilo", "lima", "mike", "nemo", "oscar", "papa", "quebec", "romeo", "sierra", "tango",
		"uniform", "victor", "whiskey", "xray", "yankee", "zulu", "ops", "sre", "dev"}
	scaleRoutes = scaleList{"home", "cart", "shop", "pay", "ship", "track", "login", "logout", "signup", "search",
		"browse", "detail", "promo", "deals", "help", "faq", "terms", "legal", "admin", "api",
		"batch", "feed", "sitemap", "health", "ready", "live", "metrics", "status", "stats"}
)

// The sentence every message starts with: 18 words, 6 of them fixed.
var scaleSentence = []scaleSlot{
	{words: &scaleServices}, {words: &scaleVerbs}, {fixed: "the"}, {words: &scaleObjects}, {fixed: "for"}, {words: &scaleActors},
	{fixed: "in"}, {words: &scaleAreas}, {words: &scaleSides}, {fixed: "after"}, {words: &scaleStates}, {words: &scaleThings},
	{words: &scaleChecks}, {fixed: "and"}, {words: &scaleDeeds}, {fixed: "the"}, {words: &scaleKinds}, {words: &scaleParts},
}

// The fields after it: the first n % 6.
var scaleFields = []scaleSlot{
	{key: "phase", words: &scalePhases}, {key: "tier", words: &scaleTiers}, {key: "mode", words: &scaleModes},
	{key: "cause", words: &scaleCauses}, {key: "team", words: &scaleOwners}, {key: "route", words: &scaleRoutes},
}

// A value that changes in every line. Each one always masks the same way for a miner: digits glued to letters
// (37ms, u04211) are one token with a digit, all of it <*>; an address leaves its key (ip=<*>).
// shortest and longest are the two ends of what render gives: the test measures the lines and checks the masks
// with them.
type scaleValue struct {
	key      string
	render   func(rng *rand.Rand) string
	shortest string
	longest  string
}

// a latency as real ones are: most of them a few tens of ms, some far slower (log-normal), 1 to 9999 ms
func scaleLatency(rng *rand.Rand) int {
	return int(math.Max(1, math.Min(9999, math.Round(math.Exp(3.2+0.9*rng.NormFloat64())))))
}

var scaleValues = []scaleValue{
	{key: "took", render: func(rng *rand.Rand) string { return fmt.Sprintf("%dms", scaleLatency(rng)) }, shortest: "1ms", longest: "9999ms"},
	{key: "user", render: func(rng *rand.Rand) string { return fmt.Sprintf("u%05d", rng.Intn(100000)) }, shortest: "u00000", longest: "u99999"},
	{key: "size", render: func(rng *rand.Rand) string { return fmt.Sprintf("%dKiB", 1+rng.Intn(9999)) }, shortest: "1KiB", longest: "9999KiB"},
	{key: "ip", render: func(rng *rand.Rand) string {
		return fmt.Sprintf("10.0.%d.%d", rng.Intn(10), 1+rng.Intn(254))
	}, shortest: "10.0.0.1", longest: "10.0.9.254"},
	/*
		6 hex characters, a digit and then a letter: always one token with a digit, all of it <*>. One of digits only
		would be a number (span=<*>), and one of letters only would not be masked: two templates for one message.
	*/
	{key: "span", render: func(rng *rand.Rand) string {
		return fmt.Sprintf("%d%c%04x", 1+rng.Intn(9), 'a'+rng.Intn(6), rng.Intn(1<<16))
	}, shortest: "1a0000", longest: "9fffff"},
	{key: "cart", render: func(rng *rand.Rand) string { return fmt.Sprintf("c%05d", rng.Intn(100000)) }, shortest: "c00000", longest: "c99999"},
	{key: "heap", render: func(rng *rand.Rand) string { return fmt.Sprintf("%dMiB", 1+rng.Intn(4096)) }, shortest: "1MiB", longest: "4096MiB"},
	{key: "order", render: func(rng *rand.Rand) string { return fmt.Sprintf("o%06d", rng.Intn(1000000)) }, shortest: "o000000", longest: "o999999"},
}

// The two values of message n: always the same two, and different from one message to the next.
func scaleValuesOf(n int) [2]scaleValue {
	count := len(scaleValues)
	first := n % count
	return [2]scaleValue{scaleValues[first], scaleValues[(first+1+(n/count)%(count-1))%count]}
}

// The level of message n: mostly INFO, some DEBUG, a few WARN; never ERROR (the canary's error is the only one).
// With Zipf the first messages are most of the log, so they are INFO and DEBUG: a log that is mostly WARN is not
// a healthy one.
func scaleLevel(n int) string {
	switch {
	case n%20 == 19:
		return "WARN"
	case n%10 >= 1 && n%10 <= 3:
		return "DEBUG"
	default:
		return "INFO"
	}
}

// The places of message n: the sentence and its fields.
func scaleSlotsOf(n int) []scaleSlot {
	return append(append([]scaleSlot{}, scaleSentence...), scaleFields[:n%scaleLengths]...)
}

// The words of message n (0 ≤ n < 5046), without its values.
func scaleWordsOf(n int) []string {
	slots := scaleSlotsOf(n)
	j := n % (scaleField * scaleField)
	a, b := j%scaleField, j/scaleField
	words := make([]string, len(slots))
	i := 0
	for p, slot := range slots {
		if slot.words == nil {
			words[p] = slot.fixed
			continue
		}
		word := slot.words[(a+b*i)%scaleField]
		i++
		if slot.key != "" {
			word = slot.key + "=" + word
		}
		words[p] = word
	}
	return words
}

func scaleText(n int) string { return strings.Join(scaleWordsOf(n), " ") }

// A line: the words of a message and its two values, as `value` gives them.
func scaleRender(text string, v [2]scaleValue, value func(scaleValue) string) string {
	return fmt.Sprintf("%s %s=%s %s=%s", text, v[0].key, value(v[0]), v[1].key, value(v[1]))
}

func scaleLineWith(n int, value func(scaleValue) string) string {
	return scaleRender(scaleText(n), scaleValuesOf(n), value)
}

func scaleLine(n int, rng *rand.Rand) string {
	return scaleLineWith(n, func(v scaleValue) string { return v.render(rng) })
}

// What each message weighs: Zipf, 1 / (i + 1), and the canary's differences of profile ab on top.
func scaleWeights(messages int, drop, triple bool) []float64 {
	weights := make([]float64, messages)
	for i, w := range abWeights(messages, drop, triple) {
		weights[i] = float64(w) / float64(i+1)
	}
	return weights
}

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
	values := make([][2]scaleValue, messages)
	for i := range texts {
		texts[i] = scaleText(i)
		values[i] = scaleValuesOf(i)
	}
	render := func(v scaleValue) string { return v.render(rng) }
	weights := scaleWeights(messages, drop, triple)
	cumulative := make([]float64, messages)
	total := 0.0
	for i, w := range weights {
		total += w
		cumulative[i] = total
	}
	interval := time.Duration(float64(time.Second) / rate)
	// a deadline, not a sleep after each line: at 500 a second, the time to write would slow the rate down
	next := time.Now()
	for {
		if rng.Intn(100) < errorPct {
			logLine("ERROR", fmt.Sprintf("checkout-v2 failed to reserve stock: timeout after %d ms", 800+rng.Intn(2200)))
		} else {
			// the message, drawn with its weight (one that weighs 0, never: a draw of exactly 0 is drawn again)
			m := sort.SearchFloat64s(cumulative, rng.Float64()*total)
			for weights[m] == 0 {
				m = sort.SearchFloat64s(cumulative, rng.Float64()*total)
			}
			logLine(scaleLevel(m), scaleRender(texts[m], values[m], render))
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
