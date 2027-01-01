package main

import "encoding/binary"

type TraceHasher struct {
	h uint64
}

const (
	fnvOffset64 uint64 = 0xcbf29ce484222325
	fnvPrime64  uint64 = 0x100000001b3
)

func NewTraceHasher() TraceHasher {
	return TraceHasher{h: fnvOffset64}
}

// WriteUint8 is the core FNV-1a single byte step
func (th *TraceHasher) WriteUint8(v uint8) {
	th.h ^= uint64(v)
	th.h *= 0x100000001b3
}

// WriteBytes hashes a byte slice
func (th *TraceHasher) WriteBytes(p []byte) {
	for _, b := range p {
		th.WriteUint8(b)
	}
}

func (th *TraceHasher) WriteUint32(v uint32) {
	var buff [4]byte
	binary.LittleEndian.PutUint32(buff[:], v)
	th.WriteBytes(buff[:])
}

func (th *TraceHasher) WriteUint64(v uint64) {
	var buff [8]byte
	binary.LittleEndian.PutUint64(buff[:], v)
	th.WriteBytes(buff[:])
}

func (th *TraceHasher) HashEvent(ev Event) {
	// ev.Time
	th.WriteUint64(ev.Time)

	// ev.Sequence
	th.WriteUint64(ev.Sequence)

	// ev.Kind
	th.WriteUint8(uint8(ev.Kind))

	// ev.Src
	th.WriteUint32(ev.Src)

	// ev.Dst
	th.WriteUint32(ev.Dst)

	// ev.MsgID
	th.WriteUint64(ev.MsgID)
}

func (th *TraceHasher) Sum64() uint64 {
	return th.h
}
