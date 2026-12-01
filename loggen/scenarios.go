package main

import (
	"fmt"
	"math/rand"
	"time"
)

/*
	Profile "shop-scenarios", for log scenarios: the steady log of a web shop, more than a hundred different messages
	at regular rates, so a baseline of it is clean and big enough to be believable. The loop ticks every second;
	each message has its own period.

	The five the demo plays with:

	  user <id> logged in              every 2 s
	  order <id> placed                every 3 s
	  job <id> finished in <n> ms      every 5 s    (v1 only: v2 no longer says it)
	  backup completed in <n> s        every 60 s   (mode backup-stops: never)
	  ERROR payment <id> declined      every 60 s   (mode error-storm: 5 a second)

	Variant v2 is "the new version": "order <id> placed via checkout-v2" instead of "order <id> placed", and
	"recommendation engine scored <n> items" instead of "job <id> finished": two new messages, two missing.

	And the background (steadyMessages): 105 more, every 10 to 120 s, so each of them shows in every 5-minute
	window of a baseline of 15 minutes. They are written as different sentences on purpose: a template miner
	merges sentences that only differ in one word once that word takes enough values.
*/

type steady struct {
	level string
	every int // seconds
	text  func(r *rand.Rand, id int) string
}

func n(r *rand.Rand, min, max int) int { return min + r.Intn(max-min+1) }

var steadyMessages = []steady{
	// authentication and sessions
	{"INFO", 10, func(r *rand.Rand, id int) string { return fmt.Sprintf("session %d refreshed its token", 7000+r.Intn(3000)) }},
	{"INFO", 15, func(r *rand.Rand, id int) string { return fmt.Sprintf("user %d logged out after %d minutes", 1000+r.Intn(9000), n(r, 2, 90)) }},
	{"WARN", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("login failed for user %d: wrong password", 1000+r.Intn(9000)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("password reset requested by user %d", 1000+r.Intn(9000)) }},
	{"INFO", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("two-factor code sent to user %d by sms", 1000+r.Intn(9000)) }},
	{"DEBUG", 20, func(r *rand.Rand, id int) string { return fmt.Sprintf("jwt signing key rotated, %d tokens still valid", n(r, 100, 900)) }},
	{"INFO", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("new account created with id %d", 20000+id) }},
	{"WARN", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("account %d locked after %d failed attempts", 1000+r.Intn(9000), n(r, 5, 9)) }},
	{"INFO", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("guest session %d started from mobile app", 9000+r.Intn(999)) }},
	{"DEBUG", 15, func(r *rand.Rand, id int) string { return fmt.Sprintf("csrf token validated in %d us", n(r, 20, 400)) }},

	// catalogue
	{"INFO", 10, func(r *rand.Rand, id int) string { return fmt.Sprintf("product %d viewed", 100+r.Intn(900)) }},
	{"DEBUG", 20, func(r *rand.Rand, id int) string { return fmt.Sprintf("catalogue page %d rendered in %d ms", n(r, 1, 40), n(r, 8, 90)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("price list reloaded with %d entries", n(r, 4000, 5000)) }},
	{"INFO", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("category tree rebuilt: %d nodes", n(r, 180, 220)) }},
	{"WARN", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("product %d has no image, using placeholder", 100+r.Intn(900)) }},
	{"INFO", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("review %d published for product %d", 30000+id, 100+r.Intn(900)) }},
	{"DEBUG", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("thumbnail cache served %d images", n(r, 10, 200)) }},
	{"INFO", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("featured products rotated, %d on the home page", n(r, 8, 16)) }},
	{"INFO", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("wishlist of user %d updated", 1000+r.Intn(9000)) }},
	{"DEBUG", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("product description translated to %d languages", n(r, 2, 6)) }},

	// search
	{"INFO", 10, func(r *rand.Rand, id int) string { return fmt.Sprintf("search returned %d results in %d ms", n(r, 0, 300), n(r, 5, 80)) }},
	{"DEBUG", 15, func(r *rand.Rand, id int) string { return fmt.Sprintf("query parser expanded %d synonyms", n(r, 0, 12)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("search index refreshed: %d documents", n(r, 4000, 5000)) }},
	{"WARN", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("slow search query took %d ms", n(r, 800, 2000)) }},
	{"INFO", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("autocomplete suggested %d terms", n(r, 1, 10)) }},
	{"DEBUG", 20, func(r *rand.Rand, id int) string { return fmt.Sprintf("facet counts computed for %d filters", n(r, 3, 15)) }},
	{"INFO", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("zero-result searches in the last hour: %d", n(r, 3, 40)) }},
	{"DEBUG", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("spell checker corrected a query of %d words", n(r, 1, 6)) }},

	// cart
	{"INFO", 10, func(r *rand.Rand, id int) string { return fmt.Sprintf("item %d added to cart %d", 100+r.Intn(900), 40000+r.Intn(5000)) }},
	{"INFO", 15, func(r *rand.Rand, id int) string { return fmt.Sprintf("cart %d emptied by its owner", 40000+r.Intn(5000)) }},
	{"INFO", 20, func(r *rand.Rand, id int) string { return fmt.Sprintf("quantity changed to %d in cart %d", n(r, 1, 9), 40000+r.Intn(5000)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("coupon %s applied to cart %d", fmt.Sprintf("SAVE%d", n(r, 5, 30)), 40000+r.Intn(5000)) }},
	{"WARN", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("coupon rejected: expired %d days ago", n(r, 1, 60)) }},
	{"INFO", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("abandoned carts reminder sent to %d users", n(r, 5, 80)) }},
	{"DEBUG", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("cart totals recalculated in %d ms", n(r, 1, 30)) }},
	{"INFO", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("saved-for-later list now holds %d items", n(r, 1, 25)) }},

	// checkout and orders
	{"INFO", 20, func(r *rand.Rand, id int) string { return fmt.Sprintf("shipping address validated for order %d", id) }},
	{"INFO", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("invoice %d generated as pdf", 80000+id) }},
	{"INFO", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("order %d cancelled by the customer", id-n(r, 10, 400)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("refund of %d.%02d EUR issued for order %d", n(r, 5, 300), n(r, 0, 99), id-n(r, 100, 900)) }},
	{"WARN", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("delivery slot full on day %d, offering the next one", n(r, 1, 28)) }},
	{"INFO", 15, func(r *rand.Rand, id int) string { return fmt.Sprintf("tax computed for region %d", n(r, 1, 52)) }},
	{"DEBUG", 20, func(r *rand.Rand, id int) string { return fmt.Sprintf("checkout step %d completed by session %d", n(r, 1, 4), 7000+r.Intn(3000)) }},
	{"INFO", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("gift wrapping requested on %d orders today", n(r, 2, 40)) }},

	// payments (the steady ones; the declined payment is the demo's own)
	{"INFO", 10, func(r *rand.Rand, id int) string { return fmt.Sprintf("payment authorized for order %d", id) }},
	{"INFO", 20, func(r *rand.Rand, id int) string { return fmt.Sprintf("3-D Secure challenge passed in %d s", n(r, 4, 40)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("settlement batch %d sent to the acquirer", 600+id/60) }},
	{"WARN", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("payment gateway latency high: %d ms", n(r, 900, 2500)) }},
	{"DEBUG", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("card tokenized, bin %d", n(r, 400000, 499999)) }},
	{"INFO", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("wallet top-up of %d EUR confirmed", n(r, 10, 200)) }},

	// inventory and warehouse
	{"INFO", 15, func(r *rand.Rand, id int) string { return fmt.Sprintf("stock reserved: %d units of sku %d", n(r, 1, 5), 100+r.Intn(900)) }},
	{"INFO", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("reservation released for sku %d after timeout", 100+r.Intn(900)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("sku %d below reorder point: %d left", 100+r.Intn(900), n(r, 1, 9)) }},
	{"INFO", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("purchase order %d sent to supplier", 70000+id/90) }},
	{"INFO", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("warehouse sync finished, %d skus changed", n(r, 0, 60)) }},
	{"DEBUG", 20, func(r *rand.Rand, id int) string { return fmt.Sprintf("bin location %d picked by robot %d", n(r, 1, 800), n(r, 1, 12)) }},
	{"INFO", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("goods receipt registered: pallet %d", 3000+id/45) }},
	{"WARN", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("stock count mismatch on shelf %d", n(r, 1, 400)) }},

	// shipping
	{"INFO", 15, func(r *rand.Rand, id int) string { return fmt.Sprintf("parcel %d labelled for courier", 900000+id) }},
	{"INFO", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("tracking event for parcel %d: in transit", 900000+id-n(r, 50, 500)) }},
	{"INFO", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("parcel %d delivered and signed", 900000+id-n(r, 500, 3000)) }},
	{"WARN", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("courier api answered 429, retrying in %d s", n(r, 1, 10)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("pickup booked for %d parcels at the warehouse", n(r, 20, 200)) }},
	{"DEBUG", 20, func(r *rand.Rand, id int) string { return fmt.Sprintf("shipping rate quoted in %d ms", n(r, 30, 300)) }},
	{"INFO", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("return label issued for order %d", id-n(r, 200, 2000)) }},
	{"WARN", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("address could not be geocoded, postcode %05d", n(r, 1000, 52999)) }},

	// notifications
	{"INFO", 10, func(r *rand.Rand, id int) string { return fmt.Sprintf("order confirmation email queued for order %d", id) }},
	{"INFO", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("push notification delivered to %d devices", n(r, 1, 50)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("newsletter batch %d sent", 100+id/60) }},
	{"WARN", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("email bounced for user %d: mailbox full", 1000+r.Intn(9000)) }},
	{"DEBUG", 20, func(r *rand.Rand, id int) string { return fmt.Sprintf("smtp connection reused %d times", n(r, 1, 100)) }},
	{"INFO", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("back-in-stock alert sent for sku %d", 100+r.Intn(900)) }},
	{"INFO", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("unsubscribe processed, %d subscribers left", n(r, 40000, 41000)) }},

	// pricing and promotions
	{"INFO", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("flash sale ends in %d minutes", n(r, 1, 59)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("dynamic pricing adjusted %d products", n(r, 1, 30)) }},
	{"DEBUG", 15, func(r *rand.Rand, id int) string { return fmt.Sprintf("promotion rules evaluated in %d us", n(r, 50, 900)) }},
	{"INFO", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("loyalty points granted: %d to user %d", n(r, 10, 500), 1000+r.Intn(9000)) }},
	{"INFO", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("currency rates updated from the central bank, %d pairs", n(r, 30, 35)) }},

	// cache
	{"DEBUG", 10, func(r *rand.Rand, id int) string { return fmt.Sprintf("redis hit ratio %d%%", n(r, 85, 99)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("cache warmed with %d keys after deploy", n(r, 2000, 8000)) }},
	{"DEBUG", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("evicted %d expired keys", n(r, 0, 400)) }},
	{"WARN", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("redis memory at %d%% of maxmemory", n(r, 70, 89)) }},
	{"DEBUG", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("http response cache stored page in %d bytes", n(r, 2000, 90000)) }},

	// database
	{"DEBUG", 10, func(r *rand.Rand, id int) string { return fmt.Sprintf("connection pool: %d active, %d idle", n(r, 1, 8), n(r, 2, 12)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("autovacuum finished on table orders in %d ms", n(r, 100, 3000)) }},
	{"WARN", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("slow query on products took %d ms", n(r, 500, 1500)) }},
	{"DEBUG", 20, func(r *rand.Rand, id int) string { return fmt.Sprintf("prepared statement cache size %d", n(r, 50, 250)) }},
	{"INFO", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("replica lag is %d ms", n(r, 0, 300)) }},
	{"INFO", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("transaction %d committed with %d rows", 500000+id, n(r, 1, 40)) }},
	{"DEBUG", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("schema version checked: %d migrations applied", n(r, 140, 140)) }},

	// http and gateway
	{"INFO", 10, func(r *rand.Rand, id int) string { return fmt.Sprintf("GET /api/products answered 200 in %d ms", n(r, 5, 60)) }},
	{"INFO", 15, func(r *rand.Rand, id int) string { return fmt.Sprintf("POST /api/cart answered 201 in %d ms", n(r, 8, 90)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("rate limit reached by client %d.%d.%d.%d", n(r, 10, 200), n(r, 0, 255), n(r, 0, 255), n(r, 1, 254)) }},
	{"INFO", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("GET /api/orders answered 404 for order %d", id+n(r, 1000, 9000)) }},
	{"DEBUG", 20, func(r *rand.Rand, id int) string { return fmt.Sprintf("tls handshake completed in %d ms", n(r, 2, 40)) }},
	{"INFO", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("websocket clients connected: %d", n(r, 20, 300)) }},
	{"WARN", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("request body too large: %d KB rejected", n(r, 2049, 9000)) }},

	// scheduler and batch
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("sitemap regenerated with %d urls", n(r, 5000, 6000)) }},
	{"INFO", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("report of daily sales exported: %d rows", n(r, 1000, 9000)) }},
	{"INFO", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("expired sessions purged: %d", n(r, 10, 500)) }},
	{"DEBUG", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("cron tick %d dispatched %d jobs", id, n(r, 0, 4)) }},
	{"INFO", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("image resize worker processed %d files", n(r, 1, 40)) }},

	// platform: health, metrics, configuration, messaging, security
	{"DEBUG", 10, func(r *rand.Rand, id int) string { return fmt.Sprintf("health check ok, uptime %d s", id) }},
	{"DEBUG", 30, func(r *rand.Rand, id int) string { return fmt.Sprintf("heap in use %d MB of %d MB", n(r, 200, 600), 1024) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("metrics flushed: %d series", n(r, 800, 1200)) }},
	{"INFO", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("feature flag snapshot loaded, %d flags", n(r, 20, 30)) }},
	{"DEBUG", 15, func(r *rand.Rand, id int) string { return fmt.Sprintf("kafka consumer lag on orders topic: %d", n(r, 0, 50)) }},
	{"INFO", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("event order-paid published to partition %d", n(r, 0, 11)) }},
	{"WARN", 120, func(r *rand.Rand, id int) string { return fmt.Sprintf("dead letter queue holds %d messages", n(r, 1, 20)) }},
	{"WARN", 90, func(r *rand.Rand, id int) string { return fmt.Sprintf("suspicious login pattern from %d countries in an hour", n(r, 3, 6)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("audit trail archived, %d entries", n(r, 500, 5000)) }},
	{"DEBUG", 45, func(r *rand.Rand, id int) string { return fmt.Sprintf("garbage collection paused the world for %d ms", n(r, 1, 30)) }},
}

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
		// the background: each message at its own period, its offset spread by its place in the list
		for i, m := range steadyMessages {
			if tick%m.every == i%m.every {
				logLine(m.level, m.text(rng, id))
			}
		}
		time.Sleep(time.Second)
	}
}
