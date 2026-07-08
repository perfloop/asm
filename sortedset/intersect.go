package sortedset

import (
	"bytes"

	"github.com/segmentio/asm/cpu"
	"github.com/segmentio/asm/cpu/x86"
	"github.com/segmentio/asm/internal"
)

func Intersect(dst, a, b []byte, size int) []byte {
	if len(a) == 0 || len(b) == 0 {
		return dst[:0]
	}
	if size <= 0 || !internal.PairMultipleOf(size, len(a), len(b)) {
		panic("input lengths must be a multiple of size")
	}
	if cap(dst) < len(a) && cap(dst) < len(b) {
		panic("cap(dst) < min(len(a),len(b))")
	}

	// Fast paths for non-overlapping sets.
	if bytes.Compare(a[len(a)-size:], b[:size]) < 0 || bytes.Compare(b[len(b)-size:], a[:size]) < 0 {
		return dst[:0]
	}

	var pos int
	imbalanceFactor := 16
	isAVX := size == 16 && cpu.X86.Has(x86.AVX)
	if isAVX {
		// Bypassing highly optimized AVX assembly (intersect16) too early introduces regression,
		// so we require a larger imbalance factor when AVX is active.
		imbalanceFactor = 256
	}

	switch {
	case len(a)*imbalanceFactor <= len(b):
		pos = intersectBinary(dst, a, b, size)
	case len(b)*imbalanceFactor <= len(a):
		pos = intersectBinary(dst, b, a, size)
	case isAVX:
		pos = intersect16(dst, a, b)
	default:
		pos = intersectGeneric(dst, a, b, size)
	}

	return dst[:pos]
}

func intersectGeneric(dst, a, b []byte, size int) int {
	i, j, k := 0, 0, 0
	for i < len(a) && j < len(b) {
		itemA := a[i : i+size]
		itemB := b[j : j+size]
		switch bytes.Compare(itemA, itemB) {
		case 0:
			copy(dst[k:k+size], itemA)
			i += size
			j += size
			k += size
		case -1:
			i += size
		case 1:
			j += size
		}
	}
	return k
}

// intersectBinary intersects a smaller sorted set with a larger sorted set
// by binary-searching elements of the smaller set in the larger set.
// It maintains a low-bound cursor to restrict the search space, achieving O(N log(M/N)) complexity.
func intersectBinary(dst, smaller, larger []byte, size int) int {
	k := 0
	low := 0
	for i := 0; i < len(smaller); i += size {
		target := smaller[i : i+size]
		idx, found := binarySearchRange(larger, target, size, low)
		if found {
			copy(dst[k:k+size], target)
			k += size
			low = idx + size
		} else {
			low = idx
		}
	}
	return k
}

// binarySearchRange searches for target in block[low:] and returns the index
// of the target or the first index where block[index] > target.
func binarySearchRange(block []byte, target []byte, size int, low int) (int, bool) {
	high := len(block)/size - 1
	lowIdx := low / size
	insertIdx := len(block) / size
	foundIdx := -1
	for lowIdx <= high {
		mid := (lowIdx + high) / 2
		midOffset := mid * size
		cmp := bytes.Compare(block[midOffset:midOffset+size], target)
		if cmp == 0 {
			foundIdx = midOffset
			high = mid - 1
		} else if cmp < 0 {
			lowIdx = mid + 1
		} else {
			insertIdx = mid
			high = mid - 1
		}
	}
	if foundIdx != -1 {
		return foundIdx, true
	}
	return insertIdx * size, false
}
