package main

import (
	"encoding/binary"
	"hash/fnv"
	"testing"
)

func TestTraceHasherMatchesStdlibFNV64a(t *testing.T) {
	inputs := []string{
		"",
		"a",
		"hello",
		"deterministic simulation trace",
	}

	for _, in := range inputs {
		t.Run("input="+in, func(t *testing.T) {
			got := NewTraceHasher()
			got.WriteBytes([]byte(in))

			want := fnv.New64a()
			_, _ = want.Write([]byte(in))

			if got.Sum64() != want.Sum64() {
				t.Fatalf("hash mismatch for %q: got 0x%x, want 0x%x", in, got.Sum64(), want.Sum64())
			}
		})
	}
}

func TestTraceHasherPrimitives(t *testing.T) {
	got := NewTraceHasher()
	got.WriteUint8(0x42)
	got.WriteUint32(0x12345678)
	got.WriteUint64(0x0102030405060708)

	want := fnv.New64a()
	_ = binary.Write(want, binary.LittleEndian, uint8(0x42))
	_ = binary.Write(want, binary.LittleEndian, uint32(0x12345678))
	_ = binary.Write(want, binary.LittleEndian, uint64(0x0102030405060708))

	if got.Sum64() != want.Sum64() {
		t.Fatalf("primitive hash mismatch: got 0x%x, want 0x%x", got.Sum64(), want.Sum64())
	}
}
