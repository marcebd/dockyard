package docks

import (
	"container/heap"
	"sort"
)

// MinDocks returns the fewest docks needed so that no dock has two
// bookings at the same time. A booking ending at 10:00 and one starting
// at 10:00 can share a dock.
func MinDocks(bookings []Booking) int {
	starts := make([]int, len(bookings))
	ends := make([]int, len(bookings))
	for i, b := range bookings {
		starts[i] = b.Start
		ends[i] = b.End
	}
	sort.Ints(starts)
	sort.Ints(ends)

	docks, freed := 0, 0
	for _, start := range starts {
		if ends[freed] <= start {
			freed++
		} else {
			docks++
		}
	}
	return docks
}

// AssignDocks returns a slice the same length as bookings.
// result[i] is the dock number (1, 2, 3, ...) for bookings[i].
// It must use exactly MinDocks(bookings) docks and never double-book a dock.
func AssignDocks(bookings []Booking) []int {
	// Visit bookings by start time, but keep their original positions
	order := make([]int, len(bookings))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool {
		return bookings[order[a]].Start < bookings[order[b]].Start
	})

	result := make([]int, len(bookings))
	docks := &dockHeap{}
	for _, i := range order {
		b := bookings[i]
		if docks.Len() > 0 && (*docks)[0].freeAt <= b.Start {
			// Reuse a freed dock
			result[i] = (*docks)[0].number
			(*docks)[0].freeAt = b.End
			heap.Fix(docks, 0)
		} else {
			// Allocate a new dock
			result[i] = docks.Len() + 1
			heap.Push(docks, dock{number: result[i], freeAt: b.End})
		}
	}
	return result
}

// PeakWindow returns the first time window when the most docks are busy:
// the moment the count first reaches its highest, the moment it drops
// again, and that highest count. Return 0, 0, 0 for no bookings.
func PeakWindow(bookings []Booking) (from, to, count int) {
	// Net change in busy docks at each moment: +1 per arrival, -1 per departure.
	change := make(map[int]int)
	for _, b := range bookings {
		change[b.Start]++
		change[b.End]--
	}

	times := make([]int, 0, len(change))
	for t := range change {
		times = append(times, t)
	}
	sort.Ints(times)

	busy, atPeak := 0, false
	for _, t := range times {
		busy += change[t]
		if busy > count {
			// New highest count: the window starts here.
			from, count, atPeak = t, busy, true
		} else if atPeak && busy < count {
			// First real drop since the peak: the window ends here.
			to, atPeak = t, false
		}
	}
	return from, to, count
}

type dock struct {
	number int
	freeAt int
}

// dockHeap keeps the dock that frees up first at index 0.
type dockHeap []dock

func (h dockHeap) Len() int           { return len(h) }
func (h dockHeap) Less(i, j int) bool { return h[i].freeAt < h[j].freeAt }
func (h dockHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *dockHeap) Push(x any)        { *h = append(*h, x.(dock)) }
func (h *dockHeap) Pop() any {
	old := *h
	last := old[len(old)-1]
	*h = old[:len(old)-1]
	return last
}