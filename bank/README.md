# bank

The three microservices of a small bank, each a Go module of its own: **login** (customers sign in), **position**
(what a customer has) and **liabilities** (what a customer owes). Together with a SPA front and a PostgreSQL
database they are the application of the IRIA demo *Banking app → business map*, where IRIA Iter maps them on the
bank's business domain and IRIA Agora says which business service a crash takes down.

| Folder | What it does |
|---|---|
| [`login/`](login/) | `POST /login` opens a session for a known customer |
| [`position/`](position/) | `GET /position?account=…`: the customer's products and their total |
| [`liabilities/`](liabilities/) | `GET /liabilities?account=…`: what the customer owes. At start it books every loan against its account |

## What goes wrong

**bank-v2** is one commit on top of **bank-v1**, in `liabilities/ledger.go`: `Load` stops checking that a loan's
account is still open, because «`NewLedger` already leaves the closed accounts out». It does — and that is exactly why
the lookup of a closed account returns `nil`. The demo bank has a loan booked to a closed account (`LN-1006` on
`ACC-0007`), so v2 panics at start, on `ledger.go:42`, and goes into `CrashLoopBackOff`.

## Building

Each service builds on its own, with `-trimpath`, so a stack trace names its files by their path in this repository
(`github.com/jfvilas/iria-demo/bank/liabilities/ledger.go:42`):

```bash
cd bank/liabilities
CGO_ENABLED=0 go build -trimpath -ldflags "-X main.version=v1" -o liabilities .
```
