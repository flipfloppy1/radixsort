// Package radixsort implements radix sorting algorithms.
package radixsort

import (
	"unsafe"
)

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// Ints sorts integers from smallest to largest.
func Ints[T Number](nums []T) {
	bitwidth := unsafe.Sizeof(*new(T))
	sortInts(nums, int(bitwidth*8)-1)
}

func sortInts[T Number](nums []T, bitIdx int) {
	if len(nums) < 2 || bitIdx < 0 {
		return
	}

	less := make([]T, 0, len(nums)/2)
	more := make([]T, 0, len(nums)/2)

	for _, n := range nums {
		if n>>bitIdx&0x1 > 0 {
			more = append(more, n)
		} else {
			less = append(less, n)
		}
	}

	sortInts(more, bitIdx-1)
	sortInts(less, bitIdx-1)

	copy(nums[:len(less)], less)
	copy(nums[len(less):], more)
}

// Strings sorts strs in lexicographic order.
func Strings(strs []string) {
	sortStrings(strs, 0)
}

// sortStrings sorts strings, starting at targetIdx.
func sortStrings(strs []string, targetIdx int) {
	if len(strs) < 2 {
		return
	}
	less := make([]string, 0)
	bins := make([][]string, 256)
	for _, str := range strs {
		if len(str) <= targetIdx {
			less = append(less, str)
		} else {
			bins[str[targetIdx]] = append(bins[str[targetIdx]], str)
		}
	}

	copy(strs[0:len(less)], less)
	idx := len(less)
	for i, bin := range bins {
		sortStrings(bin, targetIdx+1)
		copy(strs[idx:idx+len(bin)], bins[i])
		idx += len(bin)
	}
}
