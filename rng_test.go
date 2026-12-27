package main

import "testing"

func TestSplitMix64NextKnownOutputs(t *testing.T) {
	tests := []struct {
		name string
		want uint64
	}{
		{name: "Output 1", want: 0xbdd732262feb6e95},
		{name: "Output 2", want: 0x28efe333b266f103},
		{name: "Output 3", want: 0x47526757130f9f52},
		{name: "Output 4", want: 0x581ce1ff0e4ae394},
	}

	splitmix64 := NewSplitMix64(42)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitmix64.Next()
			if got != tt.want {
				t.Errorf("splitmix64.Next() = %d; want %d", got, tt.want)
			}
		})
	}
}

func TestSplitMix64NextDifferentGeneratorsSameResult(t *testing.T) {
	tests := []struct {
		name        string
		seed        uint64
		nGenerators int
		nCalls      int
	}{
		{name: "Seed 42", seed: 42, nGenerators: 3, nCalls: 1000},
		{name: "Seed 43", seed: 43, nGenerators: 3, nCalls: 1000},
		{name: "Seed 67", seed: 67, nGenerators: 3, nCalls: 1000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generators := make([]SplitMix64, tt.nGenerators)
			for i := range generators {
				generators[i] = *NewSplitMix64(tt.seed)
			}

			for range tt.nCalls {
				previous := generators[0].Next()
				for i := 1; i < tt.nGenerators; i++ {
					current := generators[i].Next()
					if previous != current {
						t.Errorf("generator[%d].Next() = %d; generator[%d].Next() = %d", i-1, previous, i, current)
					}
					previous = current
				}
			}
		})
	}
}

func TestSplitMix64BelowRangeCorrectness(t *testing.T) {
	tests := []struct {
		name   string
		bound  uint64
		nCalls int
	}{
		{name: "[0,6[", bound: 6, nCalls: 10000},
		{name: "[0,10[", bound: 10, nCalls: 1000},
		{name: "[0,1[", bound: 1, nCalls: 1000},
		{name: "[0,10000[", bound: 10000, nCalls: 1000},
	}

	splitmix64 := NewSplitMix64(42)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for range tt.nCalls {
				got := splitmix64.Below(tt.bound)

				if got >= tt.bound {
					t.Errorf("splitmix64.Below(%d) = %d; want [0, %d[", tt.bound, got, tt.bound)
				}
			}
		})
	}
}

func TestSplitMix64BelowUniformity(t *testing.T) {
	tests := []struct {
		name   string
		bound  uint64
		nCalls int
	}{
		{name: "[0,6[", bound: 6, nCalls: 10000},
	}

	splitmix64 := NewSplitMix64(42)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buckets := make([]int, tt.bound)
			for i := range buckets {
				buckets[i] = 0
			}

			for range tt.nCalls {
				buckets[splitmix64.Below(tt.bound)] += 1
			}

			expected := tt.nCalls / int(tt.bound)
			margin := 37 * 3 // standard deviation is 37.27 for 10000 calls within bounds [0, 6[
			lowerLimit := expected - margin
			upperLimit := expected + margin
			for i, bucket := range buckets {
				if bucket < lowerLimit || bucket > upperLimit {
					t.Errorf("Buckets skewed; buckets[%d] = %d, expected [%d, %d]", i, bucket, lowerLimit, upperLimit)
				}
			}
		})
	}
}
