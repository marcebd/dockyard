package docks

import (
	"testing"
	"time"
)

func b(id, s, e string) Booking {
	si, _ := parseClock(s)
	ei, _ := parseClock(e)
	return Booking{ID: id, Start: si, End: ei}
}

var cases = []struct {
	name string
	in   []Booking
	want int
}{
	{"empty", nil, 0},
	{"one", []Booking{b("A", "08:00", "09:00")}, 1},
	{"tiny", []Booking{
		b("A", "08:00", "10:00"), b("B", "09:00", "11:00"),
		b("C", "10:00", "12:00"), b("D", "09:30", "10:30"),
	}, 3},
	{"back to back shares a dock", []Booking{
		b("A", "08:00", "10:00"), b("B", "10:00", "12:00"), b("C", "12:00", "13:00"),
	}, 1},
	{"all at once", []Booking{
		b("A", "09:00", "10:00"), b("B", "09:00", "10:00"),
		b("C", "09:00", "10:00"), b("D", "09:00", "10:00"),
	}, 4},
	{"nested", []Booking{
		b("A", "06:00", "18:00"), b("B", "07:00", "08:00"), b("C", "07:30", "09:00"),
		b("D", "08:00", "08:30"), b("E", "12:00", "13:00"),
	}, 3},
	{"unsorted input", []Booking{
		b("A", "15:00", "16:00"), b("B", "08:00", "09:00"), b("C", "15:30", "17:00"),
		b("D", "08:30", "15:00"), b("E", "08:45", "08:50"),
	}, 3},
}

func TestMinDocks(t *testing.T) {
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := MinDocks(c.in); got != c.want {
				t.Errorf("got %d, want %d", got, c.want)
			}
		})
	}
}

func TestMinDocksDataFiles(t *testing.T) {
	files := map[string]int{
		"../data/bookings_small.csv":  6,
		"../data/bookings_medium.csv": 52,
	}
	for path, want := range files {
		bk, err := LoadCSV(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := MinDocks(bk); got != want {
			t.Errorf("%s: got %d, want %d", path, got, want)
		}
	}
}

func TestMinDocksIsFast(t *testing.T) {
	bk, err := LoadCSV("../data/bookings_large.csv")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	got := MinDocks(bk)
	if d := time.Since(start); d > 200*time.Millisecond {
		t.Errorf("took %v on %d bookings; aim for well under 200ms (sort, then one pass)", d, len(bk))
	}
	if got != 1013 {
		t.Errorf("got %d, want 1013", got)
	}
}

func checkAssignment(t *testing.T, in []Booking, got []int) {
	t.Helper()
	if len(got) != len(in) {
		t.Fatalf("returned %d dock numbers for %d bookings", len(got), len(in))
	}
	want := MinDocks(in)
	used := map[int]bool{}
	for i, d := range got {
		if d < 1 || d > want {
			t.Fatalf("%s got dock %d; docks must be 1..%d", in[i].ID, d, want)
		}
		used[d] = true
		for j := i + 1; j < len(in); j++ {
			if got[j] == d && in[i].Start < in[j].End && in[j].Start < in[i].End {
				t.Fatalf("dock %d double-booked: %s and %s overlap", d, in[i].ID, in[j].ID)
			}
		}
	}
	if len(used) != want {
		t.Errorf("used %d docks, should use exactly %d", len(used), want)
	}
}

func TestAssignDocks(t *testing.T) {
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			checkAssignment(t, c.in, AssignDocks(c.in))
		})
	}
	bk, _ := LoadCSV("../data/bookings_medium.csv")
	checkAssignment(t, bk, AssignDocks(bk))
}

func TestPeakWindow(t *testing.T) {
	in := []Booking{
		b("A", "08:00", "10:00"), b("B", "09:00", "11:00"),
		b("C", "10:00", "12:00"), b("D", "09:30", "10:30"),
	}
	from, to, n := PeakWindow(in)
	if n != 3 || Clock(from) != "09:30" || Clock(to) != "10:30" {
		t.Errorf("got %d docks from %s to %s, want 3 from 09:30 to 10:30", n, Clock(from), Clock(to))
	}
}
