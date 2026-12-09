package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
)

const (
	targetPath = "gno.land/r/test/rootshiftphase1v1"
	caller     = "g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj"
	publicKey  = "AmG6kzznyo1uNqWPAYU6wDpsmzQKDaEOrVRaZ08vOyX0"
)

type queryResponse struct {
	Results []struct {
		Value struct {
			Value string `json:"value"`
		} `json:"V"`
	} `json:"results"`
}

type sourceSnapshot struct {
	SchemaVersion int       `json:"schema_version"`
	Members       []member  `json:"members"`
	Pending       []pending `json:"pending"`
	Counter       int       `json:"counter"`
	Treasury      int       `json:"treasury"`
}

type member struct {
	ID     string `json:"id"`
	Points int    `json:"points"`
}

type pending struct {
	ID     string `json:"id"`
	Amount int    `json:"amount"`
}

type targetSnapshot struct {
	SchemaVersion int           `json:"schema_version"`
	Participants  []participant `json:"participants"`
	Queue         []workItem    `json:"queue"`
	Sequence      int           `json:"sequence"`
	Reserve       int           `json:"reserve"`
}

type participant struct {
	ID      string `json:"id"`
	Balance int    `json:"balance"`
}

type workItem struct {
	ID    string `json:"id"`
	Value int    `json:"value"`
}

type check struct {
	Name     string `json:"name"`
	Passed   bool   `json:"passed"`
	Expected string `json:"expected,omitempty"`
	Observed string `json:"observed,omitempty"`
}

type verification struct {
	Status string  `json:"status"`
	Checks []check `json:"checks"`
}

type txDocument struct {
	Tx struct {
		Messages []struct {
			Type   string   `json:"@type"`
			Caller string   `json:"caller"`
			Send   string   `json:"send"`
			Path   string   `json:"pkg_path"`
			Func   string   `json:"func"`
			Args   []string `json:"args"`
		} `json:"msg"`
		Fee struct {
			GasWanted string `json:"gas_wanted"`
			GasFee    string `json:"gas_fee"`
		} `json:"fee"`
		Signatures []struct {
			PublicKey struct {
				Type  string `json:"@type"`
				Value string `json:"value"`
			} `json:"pub_key"`
			Signature string `json:"signature"`
		} `json:"signatures"`
		Memo string `json:"memo"`
	} `json:"tx"`
}

func readSnapshot(path string, destination any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	line := string(data)
	if index := strings.Index(line, "data: "); index >= 0 {
		line = strings.TrimSpace(line[index+len("data: "):])
	}
	var response queryResponse
	if err := json.Unmarshal([]byte(line), &response); err != nil {
		return fmt.Errorf("decode vm/qeval_json response: %w", err)
	}
	if len(response.Results) != 1 || response.Results[0].Value.Value == "" {
		return errors.New("vm/qeval_json response did not contain exactly one string result")
	}
	var requiredFields []string
	switch destination.(type) {
	case *sourceSnapshot:
		requiredFields = []string{"schema_version", "members", "pending", "counter", "treasury"}
	case *targetSnapshot:
		requiredFields = []string{"schema_version", "participants", "queue", "sequence", "reserve"}
	default:
		return fmt.Errorf("unsupported snapshot destination %T", destination)
	}
	if err := decodeSnapshot(response.Results[0].Value.Value, destination, requiredFields...); err != nil {
		return fmt.Errorf("decode application snapshot: %w", err)
	}
	return nil
}

func decodeSnapshot(encoded string, destination any, requiredFields ...string) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(encoded), &fields); err != nil {
		return err
	}
	if fields == nil {
		return errors.New("snapshot must be a JSON object")
	}
	for _, field := range requiredFields {
		value, exists := fields[field]
		if !exists || string(value) == "null" {
			return fmt.Errorf("snapshot is missing required field %q", field)
		}
	}
	if err := json.Unmarshal([]byte(encoded), destination); err != nil {
		return err
	}
	return nil
}

func migrate(source sourceSnapshot, corruptPending, reorderPending bool) (targetSnapshot, error) {
	if source.SchemaVersion != 0 {
		return targetSnapshot{}, fmt.Errorf("unsupported source schema version %d", source.SchemaVersion)
	}
	if len(source.Members) != 2 || len(source.Pending) != 3 {
		return targetSnapshot{}, errors.New("fixture adapter requires exactly two members and three pending items")
	}
	seenMemberIDs := make(map[string]struct{}, len(source.Members))
	for _, item := range source.Members {
		if item.ID == "" {
			return targetSnapshot{}, errors.New("member ID must not be empty")
		}
		if _, exists := seenMemberIDs[item.ID]; exists {
			return targetSnapshot{}, fmt.Errorf("source member IDs must be unique: %q", item.ID)
		}
		seenMemberIDs[item.ID] = struct{}{}
	}

	queue := make([]workItem, len(source.Pending))
	seenIDs := make(map[string]struct{}, len(source.Pending))
	for i, item := range source.Pending {
		if item.ID == "" {
			return targetSnapshot{}, errors.New("pending item ID must not be empty")
		}
		if _, exists := seenIDs[item.ID]; exists {
			return targetSnapshot{}, fmt.Errorf("pending item IDs must be unique: %q", item.ID)
		}
		seenIDs[item.ID] = struct{}{}

		value := item.Amount
		if corruptPending && i == 0 {
			if value == int(^uint(0)>>1) {
				return targetSnapshot{}, errors.New("cannot corrupt pending item at maximum int value")
			}
			value++
		}
		queue[i] = workItem{ID: item.ID, Value: value}
	}
	if reorderPending {
		queue[0], queue[1] = queue[1], queue[0]
	}

	return targetSnapshot{
		SchemaVersion: 1,
		Participants: []participant{
			{ID: source.Members[0].ID, Balance: source.Members[0].Points},
			{ID: source.Members[1].ID, Balance: source.Members[1].Points},
		},
		Queue:    queue,
		Sequence: source.Counter,
		Reserve:  source.Treasury,
	}, nil
}

func verify(source sourceSnapshot, target targetSnapshot) verification {
	expectedOrder := pendingIDs(source.Pending)
	observedOrder := workItemIDs(target.Queue)
	checks := []check{
		{Name: "schema_version", Passed: target.SchemaVersion == 1},
		{Name: "participant_identity_and_balance", Passed: participantsMatch(source.Members, target.Participants)},
		{Name: "pending_identity_and_value", Passed: pendingIdentityAndValueMatch(source.Pending, target.Queue)},
		{
			Name:     "pending_order_preserved",
			Passed:   reflect.DeepEqual(expectedOrder, observedOrder),
			Expected: strings.Join(expectedOrder, ", "),
			Observed: strings.Join(observedOrder, ", "),
		},
		{Name: "counter_preserved", Passed: source.Counter == target.Sequence},
		{Name: "treasury_preserved", Passed: source.Treasury == target.Reserve},
	}
	result := verification{Status: "PASS", Checks: checks}
	for _, item := range checks {
		if !item.Passed {
			result.Status = "FAIL"
			break
		}
	}
	return result
}

func participantsMatch(source []member, target []participant) bool {
	if len(source) != len(target) {
		return false
	}
	values := make(map[string]int, len(source))
	for _, item := range source {
		if _, exists := values[item.ID]; exists {
			return false
		}
		values[item.ID] = item.Points
	}
	for _, item := range target {
		value, exists := values[item.ID]
		if !exists || value != item.Balance {
			return false
		}
		delete(values, item.ID)
	}
	return len(values) == 0
}

func pendingIdentityAndValueMatch(source []pending, target []workItem) bool {
	if len(source) != len(target) {
		return false
	}
	expected := make(map[string]int, len(source))
	for _, item := range source {
		if _, exists := expected[item.ID]; exists {
			return false
		}
		expected[item.ID] = item.Amount
	}
	for _, item := range target {
		value, exists := expected[item.ID]
		if !exists || value != item.Value {
			return false
		}
		delete(expected, item.ID)
	}
	return len(expected) == 0
}

func pendingIDs(items []pending) []string {
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	return ids
}

func workItemIDs(items []workItem) []string {
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	return ids
}

func writeTx(path string, target targetSnapshot) error {
	if len(target.Participants) != 2 || len(target.Queue) != 3 {
		return errors.New("target transaction requires exactly two participants and three queue items")
	}
	args := []string{
		target.Participants[0].ID,
		strconv.Itoa(target.Participants[0].Balance),
		target.Participants[1].ID,
		strconv.Itoa(target.Participants[1].Balance),
	}
	for _, item := range target.Queue {
		args = append(args, item.ID, strconv.Itoa(item.Value))
	}
	args = append(args, strconv.Itoa(target.Sequence), strconv.Itoa(target.Reserve))
	var tx txDocument
	tx.Tx.Messages = make([]struct {
		Type   string   `json:"@type"`
		Caller string   `json:"caller"`
		Send   string   `json:"send"`
		Path   string   `json:"pkg_path"`
		Func   string   `json:"func"`
		Args   []string `json:"args"`
	}, 1)
	tx.Tx.Messages[0].Type = "/vm.m_call"
	tx.Tx.Messages[0].Caller = caller
	tx.Tx.Messages[0].Path = targetPath
	tx.Tx.Messages[0].Func = "ImportState"
	tx.Tx.Messages[0].Args = args
	tx.Tx.Fee.GasWanted = "2000000"
	tx.Tx.Fee.GasFee = "1000000ugnot"
	tx.Tx.Signatures = make([]struct {
		PublicKey struct {
			Type  string `json:"@type"`
			Value string `json:"value"`
		} `json:"pub_key"`
		Signature string `json:"signature"`
	}, 1)
	tx.Tx.Signatures[0].PublicKey.Type = "/tm.PubKeySecp256k1"
	tx.Tx.Signatures[0].PublicKey.Value = publicKey
	tx.Tx.Memo = ""

	encoded, err := json.Marshal(tx)
	if err != nil {
		return fmt.Errorf("encode local genesis transaction: %w", err)
	}
	if err := os.WriteFile(path, append(encoded, '\n'), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func run(args []string) error {
	if len(args) < 1 {
		return errors.New("usage: adapter migrate [--corrupt-pending|--reorder-pending] <source-query> <txs-output> | verify <source-query> <target-query>")
	}
	switch args[0] {
	case "migrate":
		corrupt := false
		reorder := false
		inputs := args[1:]
		if len(inputs) > 0 {
			switch inputs[0] {
			case "--corrupt-pending":
				corrupt = true
				inputs = inputs[1:]
			case "--reorder-pending":
				reorder = true
				inputs = inputs[1:]
			}
		}
		if len(inputs) != 2 {
			return errors.New("usage: adapter migrate [--corrupt-pending|--reorder-pending] <source-query> <txs-output>")
		}
		var source sourceSnapshot
		if err := readSnapshot(inputs[0], &source); err != nil {
			return err
		}
		target, err := migrate(source, corrupt, reorder)
		if err != nil {
			return err
		}
		return writeTx(inputs[1], target)
	case "verify":
		if len(args) != 3 {
			return errors.New("usage: adapter verify <source-query> <target-query>")
		}
		var source sourceSnapshot
		if err := readSnapshot(args[1], &source); err != nil {
			return err
		}
		var target targetSnapshot
		if err := readSnapshot(args[2], &target); err != nil {
			return err
		}
		result := verify(source, target)
		encoded, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return fmt.Errorf("encode verification result: %w", err)
		}
		fmt.Fprintln(os.Stdout, string(encoded))
		if result.Status != "PASS" {
			return errors.New("one or more migration invariants failed")
		}
		return nil
	default:
		return errors.New("expected migrate or verify subcommand")
	}
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
