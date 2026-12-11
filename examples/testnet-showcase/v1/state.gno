package migrationspecimen

import "strconv"

// Escrow vault v1: account balances, an ordered pending-withdrawal queue,
// treasury/fee configuration and a monotonic sequence counter.
// Baseline state is seeded deterministically by init() only.
// The specimen exposes no public mutators: rehearsal and testnet
// inspection are read-only against this state.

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

func padNum(i int, width int) string {
	s := strconv.Itoa(i)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

func init() {
	for i := 1; i <= 12; i++ {
		accounts = append(accounts, Account{ID: "user-" + padNum(i, 2), Balance: 25000 + int64(i)*13750})
	}
	for j := 1; j <= 24; j++ {
		acct := accounts[(j*7)%12]
		pending = append(pending, Pending{ID: "w-" + padNum(j, 3), Account: acct.ID, Amount: 1000 + int64(j)*733})
	}
	treasury = "g1treasuryvault0000000000000000000000001"
	feeBps = 250
	counter = 25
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

// Render is the read-only gnoweb entrypoint. It exposes no mutation.
func Render(path string) string {
	out := "# ROOTSHIFT Migration Specimen (v1)\n\n"
	out += "Synthetic demo state for migration rehearsal. No tokens, no real funds.\n\n"
	out += "| Account | Balance |\n|---|---|\n"
	for _, a := range accounts {
		out += "| " + a.ID + " | " + strconv.FormatInt(a.Balance, 10) + " |\n"
	}
	out += "\n| Pending | Account | Amount |\n|---|---|---|\n"
	for _, p := range pending {
		out += "| " + p.ID + " | " + p.Account + " | " + strconv.FormatInt(p.Amount, 10) + " |\n"
	}
	out += "\ntreasury=" + treasury + " fee_bps=" + strconv.FormatInt(feeBps, 10) + " counter=" + strconv.FormatInt(counter, 10)
	return out
}
