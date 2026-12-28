package main

const (
	goldenGamma uint64 = 0x9e3779b97f4a7c15
	mix1        uint64 = 0xbf58476d1ce4e5b9
	mix2        uint64 = 0x94d049bb133111eb
)

// SplitMix64 is a pseudorandom number generator
// Since state is incremented by an odd constant and output function is a bijection
// (xor shifts and multiplications by odd constants are invertible), over its period
// of 2^64 the result of SplitMix is a permutation of all the 2^64 64 bit integers (no value is repeated).
type SplitMix64 struct{ state uint64 }

// NewSplitMix64 returns a new SplitMix64 generator seeded with seed
func NewSplitMix64(seed uint64) *SplitMix64 {
	return &SplitMix64{state: seed}
}

// Next advances the internal state and returns a scrambled 64 bit value
func (r *SplitMix64) Next() uint64 {
	// Stage 1: Advance
	r.state += goldenGamma
	z := r.state

	// Stage 2: Mix
	z = (z ^ (z >> 30)) * mix1
	z = (z ^ (z >> 27)) * mix2
	return z ^ (z >> 31)
}

// Below returns an unbiased random value within [0, n[
// Panics if n == 0
func (r *SplitMix64) Below(n uint64) uint64 {
	if n == 0 {
		panic("SplitMix64.Below: n must be greater than 0")
	}
	if n == 1 {
		return 0
	}

	// Calculate (2^64 - n) % n. Used to eliminate modulo bias
	threshold := (-n) % n

	x := r.Next()
	for x < threshold {
		x = r.Next()
	}
	return x % n
}
