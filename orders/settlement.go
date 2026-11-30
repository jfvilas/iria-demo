package main

import "log"

// Settlement books every order at its net amount: the amount minus the discount of its region.
type Settlement struct {
	cfg     *Config
	settled int
	total   float64
}

// Run settles one batch of orders.
func (s *Settlement) Run(batch []Order) {
	for _, o := range batch {
		rate := 0.0
		if d, ok := s.cfg.Discounts[o.Region]; ok {
			rate = d.Rate
		}
		net := o.Amount * (1 - rate)
		s.settled++
		s.total += net
		log.Printf("order %d settled region=%s amount=%.2f net=%.2f %s", o.ID, o.Region, o.Amount, net, s.cfg.Currency)
	}
	log.Printf("settlement batch done: %d orders, %d settled so far, running total %.2f %s", len(batch), s.settled, s.total, s.cfg.Currency)
}
