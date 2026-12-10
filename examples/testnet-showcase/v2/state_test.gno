package migrationspecimenv2

import (
	"strings"
	"testing"
)

func TestImportStatePopulates(t *testing.T) {
	importState("alice=100000,bob=250000,carol=75000",
		"w-001=alice=5000;w-002=bob=12000;w-003=alice=3000;w-004=carol=9000",
		"g1treasuryvault0000000000000000000000001", 250, 5)
	s := Snapshot()
	if !strings.Contains(s, `"participants":[{"id":"alice"`) {
		t.Errorf("participants not imported: %s", s)
	}
	if !strings.Contains(s, `"sequence":5`) {
		t.Errorf("sequence not imported: %s", s)
	}
}

func TestImportStateOnceOnly(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("second ImportState must panic (one-time guard)")
		}
	}()
	importState("alice=1", "w-001=alice=1", "g1treasuryvault0000000000000000000000001", 250, 6)
}
