package main

import "log"

// Settlement books every order at its net amount: the amount minus the discount of its region.
type Settlement struct {
	cfg     *Config
	settled int
	total   float64
}

// discountFor returns the discount rate of a region and the code finance books it under.
func (s *Settlement) discountFor(region string) (float64, string) {
	d := s.cfg.Discounts[region]
	return d.Rate, d.Code
}

// Run settles one batch of orders.
func (s *Settlement) Run(batch []Order) {
	for _, o := range batch {
		rate, code := s.discountFor(o.Region)
		net := o.Amount * (1 - rate)
		s.settled++
		s.total += net
		log.Printf("order %d settled region=%s amount=%.2f net=%.2f %s discount=%s", o.ID, o.Region, o.Amount, net, s.cfg.Currency, code)
	}
	log.Printf("settlement batch done: %d orders, %d settled so far, running total %.2f %s", len(batch), s.settled, s.total, s.cfg.Currency)
}
