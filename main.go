package main

import (
	"fmt"
	"os"

	"dockyard/docks"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run . data/bookings_small.csv")
		os.Exit(1)
	}
	bookings, err := docks.LoadCSV(os.Args[1])
	if err != nil {
		fmt.Println("could not load:", err)
		os.Exit(1)
	}
	fmt.Printf("Loaded %d bookings\n", len(bookings))
	fmt.Println("Fewest docks needed:", docks.MinDocks(bookings))

	assign := docks.AssignDocks(bookings)
	if len(assign) == len(bookings) && len(bookings) <= 20 {
		for i, b := range bookings {
			fmt.Printf("  %s  %s-%s  -> dock %d\n", b.ID, docks.Clock(b.Start), docks.Clock(b.End), assign[i])
		}
	}
	from, to, n := docks.PeakWindow(bookings)
	fmt.Printf("Busiest: %d docks from %s to %s\n", n, docks.Clock(from), docks.Clock(to))
}
