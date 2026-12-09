package vaultv1

import "strconv"

// Escrow vault v1: account balances, an ordered pending-withdrawal queue,
// treasury/fee configuration and a monotonic sequence counter.
// Baseline records are added by init(); SeedAccount/SeedPending demonstrate
// additional Gno-native MsgCall seeding during a rehearsal.

type Account struct {
	ID      string
	Balance int64
}

type Pending struct {
	ID      string
	Account string
	Amount  int64
}

var accounts []Account
var pending []Pending
var treasury string
var feeBps int64
var counter int64

func init() {
	accounts = []Account{
		{ID: "alice", Balance: 100000},
		{ID: "bob", Balance: 250000},
	}
	pending = []Pending{
		{ID: "w-001", Account: "alice", Amount: 5000},
		{ID: "w-002", Account: "bob", Amount: 12000},
	}
	treasury = "g1treasuryvault0000000000000000000000001"
	feeBps = 250
	counter = 3
}

// SeedAccount appends an account (unique ID enforced by the caller/rehearsal).
func SeedAccount(_ realm, id string, balance int64) {
	accounts = append(accounts, Account{ID: id, Balance: balance})
}

// SeedPending appends to the ordered pending-withdrawal queue.
func SeedPending(_ realm, id string, account string, amount int64) {
	pending = append(pending, Pending{ID: id, Account: account, Amount: amount})
	counter++
}

// Snapshot exports the full semantic v1 state as JSON for independent
// before/after invariant evaluation.
func Snapshot() string {
	out := `{"schema_version":1,"accounts":[`
	for i, a := range accounts {
		if i > 0 {
			out += ","
		}
		out += `{"id":"` + a.ID + `","balance":` + strconv.FormatInt(a.Balance, 10) + `}`
	}
	out += `],"pending":[`
	for i, p := range pending {
		if i > 0 {
			out += ","
		}
		out += `{"id":"` + p.ID + `","account":"` + p.Account + `","amount":` + strconv.FormatInt(p.Amount, 10) + `}`
	}
	out += `],"treasury":"` + treasury + `","fee_bps":` + strconv.FormatInt(feeBps, 10) +
		`,"counter":` + strconv.FormatInt(counter, 10) + `}`
	return out
}
