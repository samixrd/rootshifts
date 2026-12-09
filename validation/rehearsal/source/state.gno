package rootshiftphase1v0

import "strconv"

type Member struct {
	ID     string
	Points int
}

type Pending struct {
	ID     string
	Amount int
}

var members []Member
var pending []Pending
var counter int
var treasury int

func init() {
	members = []Member{
		{ID: "alice", Points: 13},
		{ID: "bob", Points: 7},
	}
	pending = []Pending{
		{ID: "invoice-1", Amount: 11},
		{ID: "invoice-2", Amount: 19},
		{ID: "invoice-3", Amount: 23},
	}
	counter = 4
	treasury = 100
}

func Snapshot() string {
	pendingJSON := "["
	for i, item := range pending {
		if i > 0 {
			pendingJSON += ","
		}
		pendingJSON += `{"id":"` + item.ID + `","amount":` + strconv.Itoa(item.Amount) + `}`
	}
	pendingJSON += "]"
	return `{"schema_version":0,"members":[{"id":"` + members[0].ID + `","points":` +
		strconv.Itoa(members[0].Points) + `},{"id":"` + members[1].ID +
		`","points":` + strconv.Itoa(members[1].Points) + `}],"pending":` +
		pendingJSON + `,"counter":` + strconv.Itoa(counter) + `,"treasury":` +
		strconv.Itoa(treasury) + `}`
}
