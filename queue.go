package main

type EventKind uint8

const (
	EventSend EventKind = iota + 1 // 0 catches uninitialized events
	EventDeliver
	EventDrop
	EventTimeout
)

type Event struct {
	Time     uint64
	Sequence uint64

	Kind  EventKind
	Src   uint32
	Dst   uint32
	MsgID uint64
}

type EventQueue struct {
	events []Event
}

func NewEventQueue(initialCap int) *EventQueue {
	return &EventQueue{events: make([]Event, 0, initialCap)}
}

func (q *EventQueue) Len() int {
	return len(q.events)
}

func (q *EventQueue) Push(event Event) {
	// Append to end
	q.events = append(q.events, event)
	eventIdx := q.Len() - 1

	// Sift up
	for eventIdx > 0 {
		parentIdx := (eventIdx - 1) / 2
		parentEvent := q.events[parentIdx]
		if !less(event, parentEvent) {
			break
		}

		// Swap parent and child
		q.events[parentIdx] = event
		q.events[eventIdx] = parentEvent
		eventIdx = parentIdx
	}
}

func (q *EventQueue) Peek() (Event, bool) {
	if q.Len() == 0 {
		return Event{}, false
	}
	return q.events[0], true
}

func (q *EventQueue) Pop() (Event, bool) {
	if q.Len() == 0 {
		return Event{}, false
	}
	queueLen := q.Len()
	rootEvent := q.events[0]
	q.events[0] = q.events[queueLen-1]
	q.events[queueLen-1] = Event{} // zero the last index
	q.events = q.events[:queueLen-1]

	queueLen -= 1
	currIdx := 0
	// Sift down
	for (2*currIdx)+1 < queueLen {
		leftChildIdx := (2 * currIdx) + 1
		rightChildIdx := (2 * currIdx) + 2

		smallerChildIdx := leftChildIdx
		if rightChildIdx < queueLen &&
			less(q.events[rightChildIdx], q.events[smallerChildIdx]) {
			smallerChildIdx = rightChildIdx
		}
		if !less(q.events[smallerChildIdx], q.events[currIdx]) {
			break
		}
		smallerChild := q.events[smallerChildIdx]
		q.events[smallerChildIdx] = q.events[currIdx]
		q.events[currIdx] = smallerChild
		currIdx = smallerChildIdx
	}

	return rootEvent, true
}

func less(a, b Event) bool {
	// Compare time first
	if a.Time < b.Time {
		return true
	}
	if a.Time == b.Time && a.Sequence < b.Sequence {
		return true
	}
	return false
}
