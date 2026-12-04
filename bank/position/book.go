package main

// What each customer has: the balance of the current account and the value of what they hold.

// Holding is one product a customer has: an account balance, a deposit, a fund.
type Holding struct {
	AccountID string
	Product   string
	Value     float64
}

// Position is everything a customer has, product by product, and its total.
type Position struct {
	AccountID string
	Holdings  []Holding
	Total     float64
}

// Book is the positions of every customer, by account.
type Book struct {
	byAccount map[string]*Position
}

func NewBook(holdings []Holding) *Book {
	b := &Book{byAccount: map[string]*Position{}}
	for _, h := range holdings {
		p, ok := b.byAccount[h.AccountID]
		if !ok {
			p = &Position{AccountID: h.AccountID}
			b.byAccount[h.AccountID] = p
		}
		p.Holdings = append(p.Holdings, h)
		p.Total += h.Value
	}
	return b
}

// Position of one account; false when the bank does not know it.
func (b *Book) Position(accountID string) (Position, bool) {
	p, ok := b.byAccount[accountID]
	if !ok {
		return Position{}, false
	}
	return *p, true
}

// Total is what all the customers hold.
func (b *Book) Total() float64 {
	total := 0.0
	for _, p := range b.byAccount {
		total += p.Total
	}
	return total
}

func seedHoldings() []Holding {
	return []Holding{
		{AccountID: "ACC-0001", Product: "current account", Value: 3120.55},
		{AccountID: "ACC-0001", Product: "term deposit", Value: 15000},
		{AccountID: "ACC-0002", Product: "current account", Value: 842.10},
		{AccountID: "ACC-0003", Product: "current account", Value: 12450.00},
		{AccountID: "ACC-0003", Product: "index fund", Value: 38210.40},
		{AccountID: "ACC-0004", Product: "current account", Value: 210.75},
		{AccountID: "ACC-0005", Product: "current account", Value: 5600.00},
		{AccountID: "ACC-0006", Product: "current account", Value: 1999.99},
		{AccountID: "ACC-0008", Product: "current account", Value: 760.30},
	}
}
