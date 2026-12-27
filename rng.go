package main

/*
* Since state is incremented by an odd constant and output function is a bijection
* (xor shifts and multiplications by odd constants are invertible), over its period
* of 2^64 the result of SplitMix a permutation of all the 2^64 bit integers (no value is repeated).
* For that reason it is an excellent choice to fill other generators starting from a seed
 */

type rng struct{ state uint64 }

func NewRNG(seed uint64) *rng {
	return &rng{state: seed} // seed the state with a 64 bit value
}

// function Next advances the internal state and returns its bits scrambled
func (x *rng) Next() uint64 {
	// Stage 1: Advance
	x.state += 0x9e3779b97f4a7c15
	z := x.state

	// Stage 2: Mix
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}
