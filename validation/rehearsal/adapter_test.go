package main

import (
	"fmt"
	"strconv"
	"testing"
)

var invariantNames = []string{
	"schema_version",
	"participant_identity_and_balance",
	"pending_identity_and_value",
	"pending_order_preserved",
	"counter_preserved",
	"treasury_preserved",
}

func testSource() sourceSnapshot {
	return sourceSnapshot{
		SchemaVersion: 0,
		Members: []member{
			{ID: "alice", Points: 13},
			{ID: "bob", Points: 7},
		},
		Pending: []pending{
			{ID: "invoice-1", Amount: 11},
			{ID: "invoice-2", Amount: 19},
			{ID: "invoice-3", Amount: 23},
		},
		Counter:  4,
		Treasury: 100,
	}
}

func TestValidMigrationPreservesInvariants(t *testing.T) {
	source := testSource()
	target, err := migrate(source, false, false)
	if err != nil {
		t.Fatal(err)
	}
	assertInvariantResult(t, verify(source, target), "PASS", "")
}

func TestInvariantCheckerRejectsCorruptPendingValue(t *testing.T) {
	source := testSource()
	target, err := migrate(source, true, false)
	if err != nil {
		t.Fatal(err)
	}
	assertInvariantResult(t, verify(source, target), "FAIL", "pending_identity_and_value")
}

func TestInvariantCheckerRejectsReorderedPendingItems(t *testing.T) {
	source := testSource()
	target, err := migrate(source, false, true)
	if err != nil {
		t.Fatal(err)
	}

	result := verify(source, target)
	assertInvariantResult(t, result, "FAIL", "pending_order_preserved")
	if result.Checks[2].Passed != true {
		t.Fatal("reordering also failed pending identity/value comparison")
	}
	if result.Checks[3].Expected != "invoice-1, invoice-2, invoice-3" ||
		result.Checks[3].Observed != "invoice-2, invoice-1, invoice-3" {
		t.Fatalf("order check did not report expected and observed sequences: %+v", result.Checks[3])
	}
}

func TestMigrationRejectsUnsupportedSourceShape(t *testing.T) {
	source := testSource()
	source.SchemaVersion = 2
	if _, err := migrate(source, false, false); err == nil {
		t.Fatal("unsupported source schema was accepted")
	}
}

func TestMigrationRejectsEmptyAndDuplicateIdentities(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*sourceSnapshot)
	}{
		{name: "empty member ID", mutate: func(source *sourceSnapshot) { source.Members[0].ID = "" }},
		{name: "duplicate member ID", mutate: func(source *sourceSnapshot) { source.Members[1].ID = source.Members[0].ID }},
		{name: "empty pending ID", mutate: func(source *sourceSnapshot) { source.Pending[0].ID = "" }},
		{name: "duplicate pending ID", mutate: func(source *sourceSnapshot) { source.Pending[1].ID = source.Pending[0].ID }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := testSource()
			test.mutate(&source)
			if _, err := migrate(source, false, false); err == nil {
				t.Fatal("invalid source identity was accepted")
			}
		})
	}
}

func TestMigrationAllowsDistinctItemsWithEqualValues(t *testing.T) {
	source := testSource()
	source.Pending[1].Amount = source.Pending[0].Amount
	target, err := migrate(source, false, false)
	if err != nil {
		t.Fatal(err)
	}
	assertInvariantResult(t, verify(source, target), "PASS", "")
}

func TestCorruptionDoesNotOverflowMaximumInt(t *testing.T) {
	source := testSource()
	source.Pending[0].Amount = int(^uint(0) >> 1)
	if _, err := migrate(source, true, false); err == nil {
		t.Fatal("corrupt-pending option overflowed maximum int")
	}
}

func TestDecodeSnapshotRequiresAllFieldsAndRejectsOverflow(t *testing.T) {
	for _, test := range []struct {
		name string
		data string
	}{
		{name: "missing counter", data: `{"schema_version":0,"members":[],"pending":[],"treasury":0}`},
		{name: "null counter", data: `{"schema_version":0,"members":[],"pending":[],"counter":null,"treasury":0}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			var source sourceSnapshot
			if err := decodeSnapshot(test.data, &source, "schema_version", "members", "pending", "counter", "treasury"); err == nil {
				t.Fatal("incomplete source snapshot was accepted")
			}
		})
	}

	maxInt := int(^uint(0) >> 1)
	overflow := strconv.FormatUint(uint64(maxInt)+1, 10)
	overflowFields := fmt.Sprintf(`{"schema_version":0,"members":[],"pending":[],"counter":%s,"treasury":0}`, overflow)
	var source sourceSnapshot
	if err := decodeSnapshot(overflowFields, &source, "schema_version", "members", "pending", "counter", "treasury"); err == nil {
		t.Fatal("counter outside the platform int range was accepted")
	}
}

func TestInvariantCheckerRejectsEveryPreservedFieldMismatch(t *testing.T) {
	tests := []struct {
		name   string
		failed string
		mutate func(*targetSnapshot)
	}{
		{name: "schema version", failed: "schema_version", mutate: func(target *targetSnapshot) { target.SchemaVersion++ }},
		{name: "participant balance", failed: "participant_identity_and_balance", mutate: func(target *targetSnapshot) { target.Participants[0].Balance++ }},
		{name: "counter sequence", failed: "counter_preserved", mutate: func(target *targetSnapshot) { target.Sequence++ }},
		{name: "treasury reserve", failed: "treasury_preserved", mutate: func(target *targetSnapshot) { target.Reserve++ }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := testSource()
			target, err := migrate(source, false, false)
			if err != nil {
				t.Fatal(err)
			}
			test.mutate(&target)
			assertInvariantResult(t, verify(source, target), "FAIL", test.failed)
		})
	}
}

func TestInvariantCheckerRejectsUnexpectedRecords(t *testing.T) {
	source := testSource()
	target, err := migrate(source, false, false)
	if err != nil {
		t.Fatal(err)
	}
	target.Participants = append(target.Participants, participant{ID: "mallory", Balance: 1})
	if participantsMatch(source.Members, target.Participants) {
		t.Fatal("unexpected participant was accepted")
	}

	target, err = migrate(source, false, false)
	if err != nil {
		t.Fatal(err)
	}
	target.Participants[1].ID = target.Participants[0].ID
	if participantsMatch(source.Members, target.Participants) {
		t.Fatal("duplicate participant was accepted")
	}

	target, err = migrate(source, false, false)
	if err != nil {
		t.Fatal(err)
	}
	target.Queue = append(target.Queue, workItem{ID: "invoice-4", Value: 29})
	if pendingIdentityAndValueMatch(source.Pending, target.Queue) {
		t.Fatal("unexpected pending item was accepted")
	}
	target.Queue[1].ID = target.Queue[0].ID
	if pendingIdentityAndValueMatch(source.Pending, target.Queue) {
		t.Fatal("duplicate pending item was accepted")
	}
}

func assertInvariantResult(t *testing.T, result verification, status, failedCheck string) {
	t.Helper()
	if result.Status != status {
		t.Fatalf("status = %q, want %q; checks: %+v", result.Status, status, result.Checks)
	}
	if len(result.Checks) != len(invariantNames) {
		t.Fatalf("reported %d checks, want %d: %+v", len(result.Checks), len(invariantNames), result.Checks)
	}
	for i, item := range result.Checks {
		if item.Name != invariantNames[i] {
			t.Errorf("check %d = %q, want %q", i, item.Name, invariantNames[i])
		}
		wantPassed := item.Name != failedCheck
		if item.Passed != wantPassed {
			t.Errorf("check %q passed = %t, want %t", item.Name, item.Passed, wantPassed)
		}
	}
}
