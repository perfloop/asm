package sortedset

import (
	"bytes"
	"fmt"
	"math/rand"
	"testing"
)

func TestIntersectImbalanced(t *testing.T) {
	scales := []struct {
		n, m int
	}{
		{10, 10},
		{10, 1000},
		{1000, 10},
		{100, 10000},
		{10000, 100},
		{10, 150},
		{10, 170},
	}
	size := 16
	prng := rand.New(rand.NewSource(42))
	for _, scale := range scales {
		t.Run(fmt.Sprintf("N=%d_M=%d", scale.n, scale.m), func(t *testing.T) {
			setA := randomSortedSet(prng, size, scale.n)
			setB := randomSortedSet(prng, size, scale.m)
			buf := make([]byte, size*(scale.n+scale.m))

			actual := Intersect(buf[:0], setA, setB, size)

			combined := combineArrays(setA, setB, size)
			expected := make([]byte, 0)
			if len(combined) > 0 {
				prev := combined[:size]
				for i := size; i < len(combined); i += size {
					item := combined[i : i+size]
					if bytes.Equal(item, prev) {
						expected = append(expected, item...)
					}
					prev = item
				}
			}
			assertArraysEqual(t, expected, actual, size)
		})
	}
}

func BenchmarkIntersectScale(b *testing.B) {
	scales := []struct {
		name string
		n, m int
	}{
		{"ImbalancedSmallFirst_N10_M10000", 10, 10000},
		{"ImbalancedLargeFirst_N10000_M10", 10000, 10},
		{"BalancedGuardrail_N1000_M1000", 1000, 1000},
		{"Crossover_Below_Ratio_15_N10_M150", 10, 150},
		{"Crossover_Above_Ratio_17_N10_M170", 10, 170},
	}
	size := 16
	prng := rand.New(rand.NewSource(42))
	for _, scale := range scales {
		b.Run(scale.name, func(b *testing.B) {
			setA := randomSortedSet(prng, size, scale.n)
			setB := randomSortedSet(prng, size, scale.m)
			buf := make([]byte, size*(scale.n+scale.m))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				Intersect(buf[:0], setA, setB, size)
			}
		})
	}
}
