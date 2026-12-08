package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

/*
	Profile "scale" (v5, messages of v6), for an A/B with many pods and many different messages. Every pod writes
	the first LOGGEN_MESSAGES of scaleMaxMessages generated messages (1 to 5000), taking turns evenly, at a rate it
	picks at random when it starts, between LOGGEN_RATE_MIN and LOGGEN_RATE_MAX lines a second (1 to 500): the
	pods of one Deployment share their environment, so each one draws its own. Variant "canary" has the
	differences of profile "ab" (LOGGEN_CANARY_*).

	The messages are always the same: message n is the same sentence in A, in B and in every pod. They look like
	a real log (v6): 20 to 25 words and 100 to 200 characters, a sentence and some key=value fields, as in

	  catalog rejected the batch for customer in region south after the fresh rule lookup and allowed the
	  large footer lazily phase=running #123456

	And they are DIFFERENT for a template miner, which merges two lines of the same length when they share enough
	words in the same places (Montag: half of them), or when they differ in a single place. So message n is built
	like this:

	  - a sentence of 20 words, 7 of them always the same (the, for, in…), and then n % 6 fields (0 to 5): 20
	    to 25 words, and lines of different lengths are never compared;
	  - j = n % 841 is the pair (a, b) = (j % 29, j / 29): 6 and 841 have no common factor, so every n below
	    5046 is a different length and pair, and two messages in a row differ in both. The word in the i-th varying
	    place is word (a + b·i) mod 29 of the list of that place. Two different pairs are two different lines
	    of the plane mod 29, and two lines meet in one point at most: two messages of the same length share the
	    connectors and ONE more word in the same place at most (9 of at least 23 tokens, with the time, the
	    level and the number), and differ in all the others.

	6 lengths × 29 × 29 = 5046 messages fit; 5000 are used. The words have no digits (a miner masks those), and
	each line ends with a number (#<n>), as a real log has values.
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
	scaleObjects = scaleList{"request", "batch", "record", "snapshot", "token", "cursor", "segment", "payload", "manifest", "block",
		"ticket", "voucher", "bundle", "envelope", "digest", "lease", "quota", "window", "shard", "replica",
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
	scaleThings = scaleList{"policy", "rule", "schema", "contract", "mapping", "template", "filter", "index", "journal", "registry",
		"listing", "roster", "agenda", "matrix", "graph", "tree", "table", "column", "row", "field",
		"label", "note", "selector", "binding", "route", "path", "prefix", "suffix", "pattern"}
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
	scaleManners = scaleList{"quickly", "lazily", "eagerly", "silently", "barely", "fully", "again", "early", "late", "locally",
		"remotely", "safely", "twice", "once", "upstream", "later", "inline", "offline", "online", "async",
		"sync", "manually", "smoothly", "cleanly", "abruptly", "briefly", "steadily", "rarely", "promptly"}

	scalePhases = scaleList{"pending", "running", "waiting", "ready", "done", "failed", "paused", "queued", "booting", "closing",
		"draining", "parked", "held", "armed", "idle", "busy", "warm", "cold", "hot", "spare",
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
		"kilo", "lima", "mike", "november", "oscar", "papa", "quebec", "romeo", "sierra", "tango",
		"uniform", "victor", "whiskey", "xray", "yankee", "zulu", "ops", "sre", "dev"}
	scaleRoutes = scaleList{"home", "cart", "shop", "pay", "ship", "track", "login", "logout", "signup", "search",
		"browse", "detail", "promo", "deals", "help", "faq", "terms", "legal", "admin", "api",
		"batch", "feed", "sitemap", "health", "ready", "live", "metrics", "status", "stats"}
)

// The sentence every message starts with: 20 words, 7 of them fixed.
var scaleSentence = []scaleSlot{
	{words: &scaleServices}, {words: &scaleVerbs}, {fixed: "the"}, {words: &scaleObjects}, {fixed: "for"}, {words: &scaleActors},
	{fixed: "in"}, {words: &scaleAreas}, {words: &scaleSides}, {fixed: "after"}, {fixed: "the"}, {words: &scaleStates}, {words: &scaleThings},
	{words: &scaleChecks}, {fixed: "and"}, {words: &scaleDeeds}, {fixed: "the"}, {words: &scaleKinds}, {words: &scaleParts},
	{words: &scaleManners},
}

// The fields after it: the first n % 6.
var scaleFields = []scaleSlot{
	{key: "phase", words: &scalePhases}, {key: "tier", words: &scaleTiers}, {key: "mode", words: &scaleModes},
	{key: "cause", words: &scaleCauses}, {key: "owner", words: &scaleOwners}, {key: "route", words: &scaleRoutes},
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

// The places of message n: the sentence and its fields.
func scaleSlotsOf(n int) []scaleSlot {
	return append(append([]scaleSlot{}, scaleSentence...), scaleFields[:n%scaleLengths]...)
}

// The words of message n (0 ≤ n < 5046).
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
