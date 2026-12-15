package packing

import "sort"

// BiggestFirst sorts shipments from biggest to smallest, puts each one into
// the first open container with room, and opens a new container if none fits.
// It returns how many containers were used. Every shipment fits in an empty
// container (no shipment is bigger than capacity).
func BiggestFirst(shipments []int, capacity int) int {
	// Sort a copy so the caller's slice keeps its order.
	sorted := make([]int, len(shipments))
	copy(sorted, shipments)
	sort.Sort(sort.Reverse(sort.IntSlice(sorted)))

	var room []int // room[i] is the space left in container i
	for _, size := range sorted {
		placed := false
		for i := range room {
			if size <= room[i] {
				room[i] -= size
				placed = true
				break
			}
		}
		if !placed {
			room = append(room, capacity-size)
		}
	}
	return len(room)
}

// LowerBound returns a number of containers that no packing can ever beat.
func LowerBound(shipments []int, capacity int) int {
	total := 0
	for _, size := range shipments {
		total += size
	}
	return (total + capacity - 1) / capacity // integer division, rounded up
}

// Counterexample returns shipments and a capacity where BiggestFirst uses
// more containers than the best possible packing.
func Counterexample() (shipments []int, capacity int) {
	return []int{4, 4, 3, 3, 3, 3}, 10
}
