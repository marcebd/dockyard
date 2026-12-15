package packing

import "testing"

func TestBiggestFirst(t *testing.T) {
	cases := []struct {
		in   []int
		cap  int
		want int
	}{
		{nil, 10, 0},
		{[]int{10}, 10, 1},
		{[]int{5, 5, 5, 5}, 10, 2},
		{[]int{2, 9, 3, 8, 1}, 10, 3},
		{[]int{7, 6, 5, 4, 3, 2, 1}, 10, 3},
		{[]int{6, 6, 6, 4, 4, 4}, 10, 3},
	}
	for _, c := range cases {
		if got := BiggestFirst(c.in, c.cap); got != c.want {
			t.Errorf("BiggestFirst(%v, %d) = %d, want %d", c.in, c.cap, got, c.want)
		}
	}
}

func TestLowerBound(t *testing.T) {
	if got := LowerBound([]int{5, 5, 5, 5, 3}, 10); got != 3 {
		t.Errorf("got %d, want 3", got)
	}
	if got := LowerBound([]int{5, 5}, 10); got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

// best tries every placement. Fine for under ~12 shipments.
func best(items []int, capacity int) int {
	bestN := len(items)
	var bins []int
	var try func(i int)
	try = func(i int) {
		if len(bins) >= bestN {
			return
		}
		if i == len(items) {
			bestN = len(bins)
			return
		}
		for k := range bins {
			if bins[k]+items[i] <= capacity {
				bins[k] += items[i]
				try(i + 1)
				bins[k] -= items[i]
			}
		}
		bins = append(bins, items[i])
		try(i + 1)
		bins = bins[:len(bins)-1]
	}
	try(0)
	return bestN
}

func TestCounterexample(t *testing.T) {
	items, capacity := Counterexample()
	if len(items) == 0 || len(items) > 12 || capacity <= 0 {
		t.Fatalf("give 1 to 12 shipments and a positive capacity")
	}
	for _, x := range items {
		if x <= 0 || x > capacity {
			t.Fatalf("shipment %d must be between 1 and capacity %d", x, capacity)
		}
	}
	g, o := BiggestFirst(items, capacity), best(items, capacity)
	if g <= o {
		t.Errorf("BiggestFirst used %d, best is %d: not a counterexample yet", g, o)
	} else {
		t.Logf("Nice: BiggestFirst used %d, best is %d", g, o)
	}
}
