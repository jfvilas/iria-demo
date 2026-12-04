package main

import "log"

// Account is a customer's account, and what the customer owes on it.
type Account struct {
	ID       string
	Customer string
	Closed   bool
	Owed     float64
}

// Loan is money lent against an account, and how much of it has been paid back.
type Loan struct {
	ID        string
	AccountID string
	Principal float64
	Repaid    float64
}

// Ledger books the loans of the bank against the accounts of its customers.
type Ledger struct {
	accounts map[string]*Account
	loans    []Loan
}

// NewLedger keeps the open accounts: a closed account owes nothing, and is not in the ledger.
func NewLedger(accounts []Account, loans []Loan) *Ledger {
	l := &Ledger{accounts: map[string]*Account{}, loans: loans}
	for i := range accounts {
		if !accounts[i].Closed {
			l.accounts[accounts[i].ID] = &accounts[i]
		}
	}
	return l
}

// Load books every loan against its account: what each customer owes.
func (l *Ledger) Load() {
	for _, loan := range l.loans {
		account, ok := l.accounts[loan.AccountID]
		if !ok {
			log.Printf("loan %s skipped: account %s is closed", loan.ID, loan.AccountID)
			continue
		}
		account.Owed += loan.Principal - loan.Repaid
	}
}

// Outstanding is what all the customers owe.
func (l *Ledger) Outstanding() float64 {
	total := 0.0
	for _, a := range l.accounts {
		total += a.Owed
	}
	return total
}
