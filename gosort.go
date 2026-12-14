// Civan Ozer 251ADB130
// Resources used: RTU Graded lab: Concurrent Chunk Sorting instructions and gosort_starter.zip; OpenAI ChatGPT (conversation link: https://chatgpt.com/share/6b1f939d-0af0-83eb-bf22-481b1a6e5a05); AI assistance is described in the comments below.

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Civan"
	StudentSurname = "Ozer"
	StudentID      = "251ADB130"
)

// ChunkCount returns ceil(sqrt(n)), with a minimum of four chunks.
// AI (ChatGPT): task supplied in the assignment: implement ChunkCount.
// ChatGPT generated the integer binary search below (conversation link on line 2).
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	lo, hi := 4, n
	for lo < hi {
		mid := lo + (hi-lo)/2
		// mid*mid >= n, expressed without multiplication overflow.
		if mid > (n-1)/mid {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

// SplitChunks returns exactly k chunks, with the larger ones first.
// AI (ChatGPT): task supplied in the assignment: implement SplitChunks.
// ChatGPT generated the quotient/remainder splitting logic (link on line 2).
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	base, extra := len(nums)/k, len(nums)%k
	start := 0
	for i := range chunks {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		// Limit capacity to this chunk's own range.
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices without changing either input.
// AI (ChatGPT): task supplied in the assignment: implement MergeTwo.
// ChatGPT generated the two-index merge (link on line 2).
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll combines sorted chunks by recursively merging balanced groups.
// AI (ChatGPT): task supplied in the assignment: implement MergeAll.
// ChatGPT generated the balanced merge to avoid repeatedly merging a growing
// prefix on large inputs (link on line 2).
func MergeAll(chunks [][]int) []int {
	switch len(chunks) {
	case 0:
		return nil
	case 1:
		return MergeTwo(nil, chunks[0])
	default:
		mid := len(chunks) / 2
		return MergeTwo(MergeAll(chunks[:mid]), MergeAll(chunks[mid:]))
	}
}

// SortChunks runs one goroutine for each chunk and waits for every call.
// AI (ChatGPT): task supplied in the assignment: implement SortChunks.
// ChatGPT generated this loop using the WaitGroup example in section 6 of
// the RTU instructions (link on line 2).
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a sorted result without modifying nums.
// AI (ChatGPT): task supplied in the assignment: implement ConcurrentSort.
// ChatGPT generated the copy and function pipeline (link on line 2).
func ConcurrentSort(nums []int) []int {
	work := make([]int, len(nums))
	copy(work, nums)
	k := ChunkCount(len(work))
	chunks := SplitChunks(work, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per nonblank line and reports the first error.
// AI (ChatGPT): task supplied in the assignment: implement ParseNumbers.
// ChatGPT generated the parsing loop using the RTU section 6 suggestions
// (strings.Split, strings.TrimSpace, strconv.Atoi, fmt.Errorf; link on line 2).
func ParseNumbers(text string) ([]int, error) {
	var nums []int
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
