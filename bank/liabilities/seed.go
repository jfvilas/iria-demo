package main

// The demo bank's customers: a fixed set, the same every time. ACC-0007 was closed with a loan still booked to it.

func seedAccounts() []Account {
	return []Account{
		{ID: "ACC-0001", Customer: "Ana Ruiz"},
		{ID: "ACC-0002", Customer: "Bruno Costa"},
		{ID: "ACC-0003", Customer: "Carla Mendes"},
		{ID: "ACC-0004", Customer: "David Ortega"},
		{ID: "ACC-0005", Customer: "Elena Varela"},
		{ID: "ACC-0006", Customer: "Fabio Rossi"},
		{ID: "ACC-0007", Customer: "Gloria Pinto", Closed: true},
		{ID: "ACC-0008", Customer: "Hugo Lemos"},
	}
}

func seedLoans() []Loan {
	return []Loan{
		{ID: "LN-1001", AccountID: "ACC-0001", Principal: 12000, Repaid: 4500},
		{ID: "LN-1002", AccountID: "ACC-0002", Principal: 8000, Repaid: 8000},
		{ID: "LN-1003", AccountID: "ACC-0003", Principal: 150000, Repaid: 61200},
		{ID: "LN-1004", AccountID: "ACC-0004", Principal: 5000, Repaid: 1250},
		{ID: "LN-1005", AccountID: "ACC-0005", Principal: 22000, Repaid: 9800},
		{ID: "LN-1006", AccountID: "ACC-0007", Principal: 3000, Repaid: 2400},
		{ID: "LN-1007", AccountID: "ACC-0008", Principal: 9500, Repaid: 700},
	}
}
