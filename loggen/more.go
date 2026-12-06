package main

import (
	"fmt"
	"math/rand"
)

/*
	88 more steady messages (v4), only for profile "ab": with the 112 of steadyMessages, up to 200 different
	messages for an A/B. Profile "shop-scenarios" does not use them, so its log (and the baselines captured from
	it) does not change.

	As in steadyMessages, every one is a different sentence: a template miner merges sentences that only differ in
	one word once that word takes enough values. Their period is not used by "ab", which takes turns evenly.
*/

var moreMessages = []steady{
	// payments
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("refund %d settled with the acquirer", id) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("card tokenized for customer %d", n(r, 1000, 9999)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("3-D Secure challenge took %d ms", n(r, 300, 4000)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("payout batch %d sent to %d merchants", id, n(r, 3, 40)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("currency rate feed is %d s old", n(r, 61, 300)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("invoice %d issued in PDF", id) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("ledger reconciled up to entry %d", id*7) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("gift card %d redeemed for %d EUR", id, n(r, 10, 200)) }},

	// inventory and warehouse
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("pallet %d received at dock %d", id, n(r, 1, 12)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("cycle count of aisle %d matched the books", n(r, 1, 60)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("bin %d is over capacity by %d units", id, n(r, 1, 30)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("picking route computed through %d locations", n(r, 4, 40)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("supplier %d confirmed purchase order %d", n(r, 10, 99), id) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("barcode labels printed: %d", n(r, 10, 400)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("forklift telemetry from unit %d ingested", n(r, 1, 25)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("cold room temperature reached %d C", n(r, 6, 9)) }},

	// shipping and returns
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("parcel %d handed to the courier", id) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("tracking webhook says parcel %d is out for delivery", id) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("address of shipment %d could not be geocoded", id) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("return label %d generated", id) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("returned item %d inspected and restocked", id) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("carrier quote fetched in %d ms", n(r, 40, 900)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("customs declaration filed for %d boxes", n(r, 1, 30)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("delivery slot %d is fully booked", n(r, 1, 48)) }},

	// customer service
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("support ticket %d opened by chat", id) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("agent %d closed a ticket in %d minutes", n(r, 1, 80), n(r, 2, 90)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("satisfaction survey answered with score %d", n(r, 1, 5)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("call queue waiting time is %d s", n(r, 120, 600)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("macro reply %d suggested to the agent", n(r, 1, 300)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("customer %d asked to export their data", n(r, 1000, 9999)) }},

	// marketing and content
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("newsletter campaign %d queued for %d readers", id, n(r, 1000, 50000)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("banner rotation picked creative %d", n(r, 1, 60)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("coupon %d applied to a basket", id) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("landing page variant %d served", n(r, 1, 4)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("affiliate click %d attributed to partner %d", id, n(r, 1, 90)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("blog article %d published by the editors", id) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("unsubscribe rate of campaign %d is above %d percent", id, n(r, 2, 6)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("product review %d approved by moderation", id) }},

	// pricing and promotions
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("price list %d activated for region %d", id, n(r, 1, 9)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("dynamic pricing model scored %d products", n(r, 100, 900)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("flash sale %d starts in %d minutes", id, n(r, 5, 60)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("margin below threshold on %d items", n(r, 1, 20)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("bundle offer %d created from %d products", id, n(r, 2, 5)) }},

	// loyalty and accounts
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("loyalty points granted: %d to member %d", n(r, 10, 500), n(r, 1000, 9999)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("member %d reached gold tier", n(r, 1000, 9999)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("wishlist of customer %d synced across devices", n(r, 1000, 9999)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("newsletter preference changed by account %d", n(r, 1000, 9999)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("password reset requested %d times for one account", n(r, 3, 9)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("two-factor authentication enrolled for user %d", n(r, 1000, 9999)) }},

	// fraud and risk
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("fraud model rated order %d with risk %d", id, n(r, 1, 99)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("velocity rule flagged card ending %d", n(r, 1000, 9999)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("device fingerprint %d matched a known browser", id) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("manual review released order %d", id) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("chargeback %d received from the issuer", id) }},

	// search and recommendations
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("autocomplete answered in %d ms", n(r, 2, 80)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("synonym dictionary reloaded with %d entries", n(r, 500, 2000)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("query without results logged for tuning: %d characters", n(r, 3, 40)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("similar items computed for product %d", id) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("trending list refreshed with %d products", n(r, 20, 50)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("search shard %d answered slowly", n(r, 0, 7)) }},

	// notifications
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("push notification %d delivered to %d devices", id, n(r, 1, 4)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("text message with order code %d sent", id) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("email to account %d bounced", n(r, 1000, 9999)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("notification template %d rendered", n(r, 1, 80)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("back-in-stock alert fired for %d subscribers", n(r, 1, 300)) }},

	// analytics and data
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("clickstream batch %d uploaded to the lake", id) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("session replay chunk %d compressed", id) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("conversion funnel recomputed over %d visits", n(r, 1000, 90000)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("warehouse table orders_daily loaded with %d rows", n(r, 1000, 9000)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("tracking consent missing in %d percent of visits", n(r, 1, 15)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("experiment assignment cached for visitor %d", id) }},

	// infrastructure
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("connection pool grew to %d connections", n(r, 5, 50)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("TLS certificate renews in %d days", n(r, 20, 60)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("DNS lookup of the payment gateway took %d ms", n(r, 1, 40)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("object storage upload of %d KB finished", n(r, 10, 9000)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("disk usage of the cache volume at %d percent", n(r, 80, 95)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("thread pool has %d tasks waiting", n(r, 0, 30)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("leader election won by replica %d", n(r, 0, 2)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("rate limiter refilled %d tokens", n(r, 10, 100)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("backup of the catalogue database verified in %d s", n(r, 30, 300)) }},

	// store and catalogue operations
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("store %d opened its click and collect desk", n(r, 1, 120)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("product photo %d approved for the catalogue", id) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("size guide looked up for category %d", n(r, 1, 40)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("translation of %d product texts imported", n(r, 10, 500)) }},
	{"WARN", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("product %d has no description in %d languages", id, n(r, 1, 5)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("pick-up point %d confirmed collection", n(r, 1, 900)) }},
	{"DEBUG", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("store locator answered with %d shops nearby", n(r, 1, 12)) }},
	{"INFO", 60, func(r *rand.Rand, id int) string { return fmt.Sprintf("loyalty card scanned at till %d", n(r, 1, 40)) }},
}
