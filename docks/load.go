package docks

// This file is done for you: it reads the CSV files in data/.

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Booking is one truck's reservation. Start and End are minutes since midnight.
// The dock is busy from Start up to (but not including) End.
type Booking struct {
	ID    string
	Start int
	End   int
}

// LoadCSV reads a file with header id,start,end and times like 08:30.
func LoadCSV(path string) ([]Booking, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	var out []Booking
	for i, r := range rows {
		if i == 0 {
			continue // header
		}
		s, err := parseClock(r[1])
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", i+1, err)
		}
		e, err := parseClock(r[2])
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", i+1, err)
		}
		out = append(out, Booking{ID: r[0], Start: s, End: e})
	}
	return out, nil
}

func parseClock(s string) (int, error) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 {
		return 0, fmt.Errorf("bad time %q", s)
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, fmt.Errorf("bad time %q", s)
	}
	return h*60 + m, nil
}

// Clock turns 510 into "08:30".
func Clock(min int) string {
	return fmt.Sprintf("%02d:%02d", min/60, min%60)
}
