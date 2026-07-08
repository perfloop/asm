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

func make16ByteItem(val int) []byte {
	buf := make([]byte, 16)
	buf[0] = byte(val >> 24)
	buf[1] = byte(val >> 16)
	buf[2] = byte(val >> 8)
	buf[3] = byte(val)
	return buf
}

func TestIntersectDuplicates(t *testing.T) {
	size := 16
	// 3 copies of 4
	smaller := make([]byte, 0, size*3)
	for i := 0; i < 3; i++ {
		smaller = append(smaller, make16ByteItem(4)...)
	}

	// 5 copies of 4, followed by 1000 copies of unique larger values (e.g., 5, 6, 7...) to trigger the 256x imbalance Factor
	larger := make([]byte, 0, size*1005)
	for i := 0; i < 5; i++ {
		larger = append(larger, make16ByteItem(4)...)
	}
	for i := 5; i < 1005; i++ {
		larger = append(larger, make16ByteItem(i)...)
	}

	buf := make([]byte, len(smaller)+len(larger))
	actual := Intersect(buf[:0], smaller, larger, size)

	// We expect exactly 3 copies of 4 because min(3, 5) = 3
	expect := make([]byte, 0, size*3)
	for i := 0; i < 3; i++ {
		expect = append(expect, make16ByteItem(4)...)
	}

	assertArraysEqual(t, expect, actual, size)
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
