package rootshiftphase1v1

import "strconv"

type Participant struct {
	ID      string
	Balance int
}

type WorkItem struct {
	ID    string
	Value int
}

var participants []Participant
var queue []WorkItem
var sequence int
var reserve int

func ImportState(
	_ realm,
	firstID string,
	firstBalance int,
	secondID string,
	secondBalance int,
	firstItemID string,
	firstItemValue int,
	secondItemID string,
	secondItemValue int,
	thirdItemID string,
	thirdItemValue int,
	nextSequence int,
	reserveBalance int,
) {
	participants = []Participant{
		{ID: firstID, Balance: firstBalance},
		{ID: secondID, Balance: secondBalance},
	}
	queue = []WorkItem{
		{ID: firstItemID, Value: firstItemValue},
		{ID: secondItemID, Value: secondItemValue},
		{ID: thirdItemID, Value: thirdItemValue},
	}
	sequence = nextSequence
	reserve = reserveBalance
}

func Snapshot() string {
	queueJSON := "["
	for i, item := range queue {
		if i > 0 {
			queueJSON += ","
		}
		queueJSON += `{"id":"` + item.ID + `","value":` + strconv.Itoa(item.Value) + `}`
	}
	queueJSON += "]"
	return `{"schema_version":1,"participants":[{"id":"` + participants[0].ID +
		`","balance":` + strconv.Itoa(participants[0].Balance) +
		`},{"id":"` + participants[1].ID + `","balance":` +
		strconv.Itoa(participants[1].Balance) + `}],"queue":` + queueJSON +
		`,"sequence":` + strconv.Itoa(sequence) + `,"reserve":` +
		strconv.Itoa(reserve) + `}`
}
