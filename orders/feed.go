package main

// Order is one order waiting to be settled.
type Order struct {
	ID     int
	Region string
	Amount float64
}

// The upstream order feed. Deterministic, so every run of the demo behaves the same: the regions come
// round in this order, and the sixth order of every round is from LATAM.
var feedRegions = []string{"EMEA", "NA", "APAC", "EMEA", "NA", "LATAM"}

// Feed hands out the orders that arrived since the last batch.
type Feed struct {
	next int
}

// Batch returns the next n orders.
func (f *Feed) Batch(n int) []Order {
	batch := make([]Order, 0, n)
	for i := 0; i < n; i++ {
		f.next++
		batch = append(batch, Order{
			ID:     f.next,
			Region: feedRegions[(f.next-1)%len(feedRegions)],
			Amount: float64(40 + (f.next*37)%160),
		})
	}
	return batch
}
