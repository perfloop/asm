package sortedset

import (
	"math/rand"
	"testing"
)

func BenchmarkIntersectScaleCrossover(b *testing.B) {
	scales := []struct {
		name string
		n, m int
	}{
		{"Crossover_Below_Ratio_15_N10_M150", 10, 150},
		{"Crossover_Above_Ratio_17_N10_M170", 10, 170},
		{"Crossover_Below_Ratio_240_N10_M2400", 10, 2400},
		{"Crossover_Above_Ratio_270_N10_M2700", 10, 2700},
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
