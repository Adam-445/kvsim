package main

import (
	"fmt"
	"slices"
)

// NetConfig controls simulated network loss and latency
type NetConfig struct {
	DropPct    uint64
	MinDelay   uint64
	DelayRange uint64
}

// Actor represents a simulated node reacting to delivered events
type Actor interface {
	Step(now uint64, event Event) []Event
}

type SimStats struct {
	Sent      uint64
	Delivered uint64
	Dropped   uint64
	TraceHash uint64
	FinalTime uint64
}

// Sim is a deterministic network simulator
type Sim struct {
	now      uint64
	seq      uint64
	draws    []uint64
	actors   []Actor
	step     uint64
	maxSteps uint64

	rng    SplitMix64
	queue  *EventQueue
	hasher TraceHasher
	net    NetConfig

	stats SimStats
}

func NewSim(seed uint64, net NetConfig, maxSteps uint64, actors []Actor) (*Sim, error) {
	if net.DropPct > 100 || net.MinDelay == 0 {
		return nil, fmt.Errorf("invalid simulator config: %+v", net)
	}

	return &Sim{
		rng:      NewSplitMix64(seed),
		net:      net,
		hasher:   NewTraceHasher(),
		maxSteps: maxSteps,
		actors:   slices.Clone(actors),
		queue:    NewEventQueue(0),
	}, nil
}

func (s *Sim) advanceTo(eventTime uint64) {
	if eventTime < s.now {
		panic("clock moved backward")
	}
	s.now = eventTime
}

func (s *Sim) drawBelow(n uint64) uint64 {
	draw := s.rng.Below(n)
	s.draws = append(s.draws, draw)
	return draw
}

func (s *Sim) nextSeq() uint64 {
	s.seq++
	return s.seq
}

// Send enqueues a message from src to dst, or drops it immediately per DropPct
// Panics if dst does not map to a valid, non-nil actor
func (s *Sim) Send(src, dst uint32, msgID uint64) {
	if dst >= uint32(len(s.actors)) || s.actors[dst] == nil {
		panic(fmt.Sprintf("invalid dst: src = %d, dst = %d, len(s.actors) = %d", src, dst, len(s.actors)))
	}
	s.stats.Sent++

	if s.net.DropPct > 0 && s.drawBelow(100) < s.net.DropPct {
		// Dropped events get a sequence of 0 (because they are never queued)
		dropEvent := Event{Time: s.now, Src: src, Dst: dst, Kind: EventDrop, MsgID: msgID}
		s.hasher.HashEvent(dropEvent)
		s.stats.Dropped++
		return
	}

	delay := s.net.MinDelay
	if s.net.DelayRange > 0 {
		delay += s.drawBelow(s.net.DelayRange)
	}
	ev := Event{Time: s.now + delay, Sequence: s.nextSeq(), Src: src, Dst: dst, Kind: EventDeliver, MsgID: msgID}
	s.queue.Push(ev)
}

// Run processes queued events in causal order until the queue drains or maxSteps is reached
func (s *Sim) Run() error {
	for s.queue.Len() > 0 {
		if s.step >= s.maxSteps {
			return fmt.Errorf("simulator reached max steps: s.step = %d", s.step)
		}

		ev, ok := s.queue.Pop()
		if !ok {
			panic("attempted pop from an empty queue")
		}

		s.advanceTo(ev.Time)
		s.step++
		s.hasher.HashEvent(ev)
		if ev.Kind == EventDeliver {
			s.stats.Delivered++
		}

		for _, retEv := range s.actors[ev.Dst].Step(s.now, ev) {
			s.Send(ev.Dst, retEv.Dst, retEv.MsgID)
		}
	}
	return nil
}

// Hash returns the FNV-1a fingerprint of all events processed or dropped so far
func (s *Sim) Hash() uint64 {
	return s.hasher.Sum64()
}

// Draws returns a copy of all RNG values sampled during the simulation
func (s *Sim) Draws() []uint64 {
	return slices.Clone(s.draws)
}

// Now returns the current simulation clock in ticks
func (s *Sim) Now() uint64 {
	return s.now
}

func (s *Sim) Stats() SimStats {
	out := s.stats
	out.TraceHash = s.Hash()
	out.FinalTime = s.Now()
	return out
}
