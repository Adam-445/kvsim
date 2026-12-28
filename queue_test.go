package main

import (
	"slices"
	"sort"
	"testing"
)

func TestEventQueueBasicOperations(t *testing.T) {
	q := NewEventQueue(0)

	if got := q.Len(); got != 0 {
		t.Errorf("new queue Len() = %d, want 0", got)
	}

	if _, ok := q.Peek(); ok {
		t.Errorf("Peek() on empty returned true; want false")
	}

	if _, ok := q.Pop(); ok {
		t.Errorf("Pop() on empty queue returned true; want false")
	}

	want := Event{Time: 100, Sequence: 1}
	q.Push(want)
	if got := q.Len(); got != 1 {
		t.Fatalf("after Push, Len() = %d; want 1", got)
	}

	gotPeek, ok := q.Peek()
	if !ok {
		t.Fatalf("Peek() on non empty queue returned returned false; want true")
	}
	if gotPeek != want {
		t.Errorf("Peek() = %+v; want = %+v", gotPeek, want)
	}

	if got := q.Len(); got != 1 {
		t.Errorf("after Peek(), Len() = %d; want 1", got)
	}

	gotPop, ok := q.Pop()
	if !ok {
		t.Fatal("Pop() on non empty queue returned false; want true")
	}
	if gotPop != want {
		t.Errorf("Pop() = %+v; want %+v", gotPop, want)
	}

	if got := q.Len(); got != 0 {
		t.Errorf("after Pop(), Len() = %d; want 0", got)
	}
}

func TestEventQueueOrdering(t *testing.T) {
	tests := []struct {
		name  string
		input []Event
		want  []Event
	}{
		{
			name: "Ascending insertion",
			input: []Event{
				{Time: 10, Sequence: 0},
				{Time: 20, Sequence: 1},
				{Time: 30, Sequence: 2},
			},
			want: []Event{
				{Time: 10, Sequence: 0},
				{Time: 20, Sequence: 1},
				{Time: 30, Sequence: 2},
			},
		},
		{
			name: "Descending insertion",
			input: []Event{
				{Time: 30, Sequence: 2},
				{Time: 20, Sequence: 1},
				{Time: 10, Sequence: 0},
			},
			want: []Event{
				{Time: 10, Sequence: 0},
				{Time: 20, Sequence: 1},
				{Time: 30, Sequence: 2},
			},
		},
		{
			name: "Mixed timestamps",
			input: []Event{
				{Time: 30, Sequence: 0},
				{Time: 10, Sequence: 3},
				{Time: 20, Sequence: 2},
				{Time: 10, Sequence: 1},
				{Time: 20, Sequence: 1},
			},
			want: []Event{
				{Time: 10, Sequence: 1},
				{Time: 10, Sequence: 3},
				{Time: 20, Sequence: 1},
				{Time: 20, Sequence: 2},
				{Time: 30, Sequence: 0},
			},
		},
		{
			name: "Identical timestamps",
			input: []Event{
				{Time: 100, Sequence: 4},
				{Time: 100, Sequence: 1},
				{Time: 100, Sequence: 3},
				{Time: 100, Sequence: 0},
				{Time: 100, Sequence: 2},
			},
			want: []Event{
				{Time: 100, Sequence: 0},
				{Time: 100, Sequence: 1},
				{Time: 100, Sequence: 2},
				{Time: 100, Sequence: 3},
				{Time: 100, Sequence: 4},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := NewEventQueue(len(tt.input))

			for _, ev := range tt.input {
				q.Push(ev)
			}

			for i, wantEvent := range tt.want {
				gotEvent, ok := q.Pop()
				if !ok {
					t.Fatalf("step %d: Pop() returned ok = false; want %+v", i, wantEvent)
				}
				if gotEvent != wantEvent {
					t.Errorf("step %d: Pop() = %+v; want %+v", i, gotEvent, wantEvent)
				}
			}

			if gotLen := q.Len(); gotLen != 0 {
				t.Errorf("after popping all elements, Len() = %d; want 0", gotLen)
			}
			if extra, ok := q.Pop(); ok {
				t.Errorf("Pop() on drained queue returned %+v, true; want false", extra)
			}
		})
	}
}

func TestEventQueueHeapInvariant(t *testing.T) {
	events := []Event{
		// Ascending timestamps
		{Time: 10, Sequence: 1},
		{Time: 20, Sequence: 2},
		{Time: 30, Sequence: 3},
		// Descending timestamps
		{Time: 25, Sequence: 4},
		{Time: 15, Sequence: 5},
		{Time: 5, Sequence: 6},
		// Shared timestamps with varying sequence numbers
		{Time: 20, Sequence: 0},
		{Time: 20, Sequence: 5},
		{Time: 10, Sequence: 0},
		{Time: 30, Sequence: 1},
	}

	q := NewEventQueue(len(events))

	for i, ev := range events {
		q.Push(ev)
		t.Logf("after Push #%d (%+v)", i, ev)
		assertHeapInvariant(t, q)
	}

	q.Pop()
	assertHeapInvariant(t, q)

	q.Push(Event{Time: 12, Sequence: 0})
	assertHeapInvariant(t, q)

	q.Push(Event{Time: 20, Sequence: 1})
	assertHeapInvariant(t, q)

	for q.Len() > 0 {
		ev, ok := q.Pop()
		if !ok {
			t.Fatal("Pop() returned false while Len() > 0")
		}
		t.Logf("after Pop (%+v)", ev)
		assertHeapInvariant(t, q)
	}
}

func assertHeapInvariant(t *testing.T, q *EventQueue) {
	t.Helper()

	for childIdx := 1; childIdx < q.Len(); childIdx++ {
		parentIdx := (childIdx - 1) / 2
		child := q.events[childIdx]
		parent := q.events[parentIdx]

		if less(child, parent) {
			t.Fatalf("heap invariant violated: child[%d] (%+v) has higher priority than parent[%d] (%+v)",
				childIdx, child, parentIdx, parent)
		}
	}
}

func TestEventQueueDifferential(t *testing.T) {
	const numEvents = 1000

	input := make([]Event, numEvents)
	for i := range numEvents {
		input[i] = Event{
			Time:     uint64((i * 31) % 97),
			Sequence: uint64(i),
		}
	}

	expected := slices.Clone(input)
	sort.Slice(expected, func(i, j int) bool {
		return less(expected[i], expected[j])
	})

	q := NewEventQueue(numEvents)
	for _, ev := range input {
		q.Push(ev)
	}

	if gotLen := q.Len(); gotLen != numEvents {
		t.Fatalf("after pushing %d events, Len()=%d; want %d", numEvents, gotLen, numEvents)
	}

	for i, wantEvent := range expected {
		gotEvent, ok := q.Pop()
		if !ok {
			t.Fatalf("pop #%d: Pop() returned ok = false; want %+v", i, wantEvent)
		}
		if gotEvent != wantEvent {
			t.Fatalf("pop #%d: Pop() = %+v; want %+v", i, gotEvent, wantEvent)
		}

		assertHeapInvariant(t, q)
	}

	if gotLen := q.Len(); gotLen != 0 {
		t.Errorf("after popping all %d events, Len() = %d; want 0", numEvents, gotLen)
	}
	if extra, ok := q.Pop(); ok {
		t.Errorf("Pop() on empty queue returned %+v, true; want false", extra)
	}
}
