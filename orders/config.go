package main

// Discount is the agreement of one sales region: the rate taken off every order and the code the
// finance team books it under.
type Discount struct {
	Rate float64
	Code string
}

// Config is what the settlement job needs. A real service would read it from a configuration service;
// here it is fixed. LATAM has no entry on purpose: there is no discount agreement for that region yet.
type Config struct {
	Currency  string
	Discounts map[string]*Discount
}

func loadConfig() *Config {
	return &Config{
		Currency: "EUR",
		Discounts: map[string]*Discount{
			"EMEA": {Rate: 0.05, Code: "EMEA-5"},
			"NA":   {Rate: 0.03, Code: "NA-3"},
			"APAC": {Rate: 0.04, Code: "APAC-4"},
		},
	}
}
