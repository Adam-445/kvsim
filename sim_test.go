package main

import (
	"slices"
	"testing"
)

// sinkActor records delivered events without sending replies
type sinkActor struct {
	received []Event
}

func (a *sinkActor) Step(now uint64, ev Event) []Event {
	a.received = append(a.received, ev)
	return nil
}

// pingPongActor bounces every message back to its sender forever.
type pingPongActor struct{}

func (a *pingPongActor) Step(now uint64, ev Event) []Event {
	return []Event{{Dst: ev.Src, MsgID: ev.MsgID + 1}}
}

func TestSim_DeterminismAndSeedSensitivity(t *testing.T) {
	runWithSeed := func(seed uint64) (*Sim, []Event) {
		sink := &sinkActor{}
		actors := []Actor{&sinkActor{}, sink}
		net := NetConfig{DropPct: 20, MinDelay: 1, DelayRange: 50}

		sim, err := NewSim(seed, net, 10_000, actors)
		if err != nil {
			t.Fatalf("NewSim failed: %v", err)
		}

		for i := range uint64(100) {
			sim.Send(0, 1, i)
		}
		if err := sim.Run(); err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		return sim, sink.received
	}

	simA, recvA := runWithSeed(42)
	simB, recvB := runWithSeed(42)

	if simA.Stats() != simB.Stats() {
		t.Fatalf("stats mismatch for identical seed: got %+v, want %+v", simA.Stats(), simB.Stats())
	}
	if !slices.Equal(simA.Draws(), simB.Draws()) {
		t.Fatalf("RNG draws mismatch for identical seed")
	}
	if !slices.Equal(recvA, recvB) {
		t.Fatalf("delivered event sequences differ for identical seed")
	}

	simC, _ := runWithSeed(43)
	if simA.Hash() == simC.Hash() {
		t.Fatalf("expected different trace hashes for seed 42 vs 43, both got 0x%x", simA.Hash())
	}
}

func TestSim_MonotonicClockAndAccounting(t *testing.T) {
	// Normal termination -> Sent == Delivered + Dropped & monotonic time
	sink := &sinkActor{}
	net := NetConfig{DropPct: 25, MinDelay: 1, DelayRange: 40}
	sim, err := NewSim(99, net, 10_000, []Actor{&sinkActor{}, sink})
	if err != nil {
		t.Fatalf("NewSim failed: %v", err)
	}

	for i := range uint64(200) {
		sim.Send(0, 1, i)
	}
	if err := sim.Run(); err != nil {
		t.Fatalf("expected clean Run(), got error: %v", err)
	}

	var prevTime uint64
	for i, ev := range sink.received {
		if ev.Time < prevTime {
			t.Fatalf("clock moved backward at delivery %d: %d < %d", i, ev.Time, prevTime)
		}
		prevTime = ev.Time
	}

	stats := sim.Stats()
	if stats.Sent != stats.Delivered+stats.Dropped {
		t.Fatalf("accounting mismatch: Sent (%d) != Delivered (%d) + Dropped (%d)",
			stats.Sent, stats.Delivered, stats.Dropped)
	}

	// Infinite ping-pong -> hits maxSteps and leaves events unpopped
	pongActors := []Actor{&pingPongActor{}, &pingPongActor{}}
	pongSim, err := NewSim(7, NetConfig{DropPct: 0, MinDelay: 1, DelayRange: 5}, 50, pongActors)
	if err != nil {
		t.Fatalf("NewSim failed: %v", err)
	}

	pongSim.Send(0, 1, 1)
	if err := pongSim.Run(); err == nil {
		t.Fatalf("expected maxSteps error on ping-pong simulation, got nil")
	}

	pongStats := pongSim.Stats()
	if pongStats.Sent <= pongStats.Delivered+pongStats.Dropped {
		t.Fatalf("expected stranded queued events (Sent > Delivered + Dropped), got %+v", pongStats)
	}
}

func TestSim_DropBoundsAndExtremes(t *testing.T) {
	t.Run("20_percent_drop_band", func(t *testing.T) {
		sim, err := NewSim(12345, NetConfig{DropPct: 20, MinDelay: 1, DelayRange: 10}, 10_000, []Actor{&sinkActor{}, &sinkActor{}})
		if err != nil {
			t.Fatalf("NewSim failed: %v", err)
		}
		for i := range uint64(500) {
			sim.Send(0, 1, i)
		}
		if err := sim.Run(); err != nil {
			t.Fatalf("Run failed: %v", err)
		}

		dropped := sim.Stats().Dropped
		if dropped < 60 || dropped > 140 {
			t.Fatalf("expected Dropped in [60, 140] for 500 sends at 20%%, got %d", dropped)
		}
	})

	t.Run("zero_drops", func(t *testing.T) {
		sim, err := NewSim(12345, NetConfig{DropPct: 0, MinDelay: 5, DelayRange: 0}, 10_000, []Actor{&sinkActor{}, &sinkActor{}})
		if err != nil {
			t.Fatalf("NewSim failed: %v", err)
		}
		for i := range uint64(50) {
			sim.Send(0, 1, i)
		}
		if err := sim.Run(); err != nil {
			t.Fatalf("Run failed: %v", err)
		}

		stats := sim.Stats()
		if stats.Dropped != 0 || stats.Delivered != 50 {
			t.Fatalf("expected 0 drops and 50 deliveries, got %+v", stats)
		}
	})

	t.Run("hundred_percent_drops", func(t *testing.T) {
		sim, err := NewSim(12345, NetConfig{DropPct: 100, MinDelay: 5, DelayRange: 20}, 10_000, []Actor{&sinkActor{}, &sinkActor{}})
		if err != nil {
			t.Fatalf("NewSim failed: %v", err)
		}
		for i := range uint64(50) {
			sim.Send(0, 1, i)
		}
		if err := sim.Run(); err != nil {
			t.Fatalf("Run failed: %v", err)
		}

		stats := sim.Stats()
		if stats.Delivered != 0 || stats.Dropped != 50 || stats.FinalTime != 0 {
			t.Fatalf("expected 0 deliveries, 50 drops, FinalTime 0 got %+v", stats)
		}
	})
}

func TestSim_PacketReordering(t *testing.T) {
	sink := &sinkActor{}
	net := NetConfig{DropPct: 0, MinDelay: 1, DelayRange: 50}
	sim, err := NewSim(42, net, 10_000, []Actor{&sinkActor{}, sink})
	if err != nil {
		t.Fatalf("NewSim failed: %v", err)
	}

	for i := range uint64(100) {
		sim.Send(0, 1, i)
	}
	if err := sim.Run(); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	var maxMsgID uint64
	reordered := false
	for _, ev := range sink.received {
		if ev.MsgID < maxMsgID {
			reordered = true
			break
		}
		maxMsgID = ev.MsgID
	}

	if !reordered {
		t.Fatalf("expected at least one out of order delivery with DelayRange=50 across 100 sends")
	}
}

func TestSim_Guardrails(t *testing.T) {
	actors := []Actor{&sinkActor{}}

	if _, err := NewSim(1, NetConfig{DropPct: 101, MinDelay: 1}, 100, actors); err == nil {
		t.Fatalf("expected error for DropPct > 100, got nil")
	}

	if _, err := NewSim(1, NetConfig{DropPct: 0, MinDelay: 0}, 100, actors); err == nil {
		t.Fatalf("expected error for MinDelay == 0, got nil")
	}

	sim, err := NewSim(1, NetConfig{DropPct: 0, MinDelay: 1}, 100, actors)
	if err != nil {
		t.Fatalf("NewSim failed: %v", err)
	}

	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic when sending to out of range dst, did not panic")
		}
	}()
	sim.Send(0, 99, 1) // Should panic
}
