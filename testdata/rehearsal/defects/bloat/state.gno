package vaultv2

import (
	"strconv"
	"strings"
)

// Escrow vault v2: schema renamed (accounts->participants,
// pending->withdrawals, treasury->reserve, counter->sequence).
// ImportState is the Gno-native migration entrypoint: it parses the typed
// migration arguments and materializes the complete v2 state in-realm.

type Participant struct {
	ID      string
	Balance int64
}

type Withdrawal struct {
	ID      string
	Account string
	Amount  int64
}

var participants []Participant
var withdrawals []Withdrawal
var reserve string
var feeBps int64
var sequence int64

func parseAccounts(csv string) []Participant {
	if csv == "" {
		return []Participant{}
	}
	parts := strings.Split(csv, ",")
	out := make([]Participant, 0, len(parts))
	for _, p := range parts {
		kv := strings.SplitN(p, "=", 2)
		bal, _ := strconv.ParseInt(kv[1], 10, 64)
		out = append(out, Participant{ID: kv[0], Balance: bal})
	}
	return out
}

func parsePending(csv string) []Withdrawal {
	if csv == "" {
		return []Withdrawal{}
	}
	parts := strings.Split(csv, ";")
	out := make([]Withdrawal, 0, len(parts))
	for _, p := range parts {
		kv := strings.Split(p, "=")
		amt, _ := strconv.ParseInt(kv[2], 10, 64)
		out = append(out, Withdrawal{ID: kv[0], Account: kv[1], Amount: amt})
	}
	return out
}

// ImportState executes the v1->v2 migration inside the Gno runtime.
func ImportState(_ realm, accountsCSV string, pendingCSV string, newTreasury string, newFeeBps int64, newCounter int64) {
	participants = parseAccounts(accountsCSV)
	withdrawals = parsePending(pendingCSV)
	reserve = newTreasury
	feeBps = newFeeBps
	sequence = newCounter
}

var note string

func init() { pad := ""; for i := 0; i < 60000; i++ { pad += "x" }; note = pad } // DEFECT: excessive persistent storage

// Snapshot exports the full semantic v2 state as JSON.
func Snapshot() string {
	out := `{"schema_version":2,"participants":[`
	for i, a := range participants {
		if i > 0 {
			out += ","
		}
		out += `{"id":"` + a.ID + `","balance":` + strconv.FormatInt(a.Balance, 10) + `}`
	}
	out += `],"withdrawals":[`
	for i, p := range withdrawals {
		if i > 0 {
			out += ","
		}
		out += `{"id":"` + p.ID + `","account":"` + p.Account + `","amount":` + strconv.FormatInt(p.Amount, 10) + `}`
	}
	out += `],"reserve":"` + reserve + `","fee_bps":` + strconv.FormatInt(feeBps, 10) +
		`,"sequence":` + strconv.FormatInt(sequence, 10) + `}`
	return out
}
