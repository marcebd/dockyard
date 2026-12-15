# Dockyard: a 2-hour Go practice project

You run the loading docks at a busy port. Trucks book a dock for a time window.
Your job: use as few docks as possible, then tell every truck which dock to go to.
After a break, you pack cargo into containers.

Everything is plain Go with no outside libraries. The tests are your scoreboard:
they fail now and turn green as you solve each step.

## Setup (in your Mac terminal)

1. Install Go if you don't have it: https://go.dev/dl/ (or `brew install go`).
2. In VS Code, install the "Go" extension (by the Go Team at Google).
3. Open this `dockyard` folder in VS Code.
4. In VS Code's terminal, run the tests:

```
go test ./...
```

Run one part only:

```
go test ./docks
go test ./packing
```

Run the program on the real data files:

```
go run . data/bookings_small.csv
```

## The rules of a booking

- Each booking has an id, a start time and an end time, like `T07,08:30,10:15`.
- A booking holds the dock from its start up to its end. If one truck leaves
  at 10:00 and another arrives at 10:00, they **can** share the dock.
- Times are minutes since midnight once loaded (08:30 becomes 510).

## Part 1: Docks (0:15 to 0:55)

Open `docks/docks.go`. Fill in, in order:

| Level | Function | Goal | Test |
|---|---|---|---|
| 1 | `MinDocks` | Fewest docks so no two bookings on one dock overlap | `go test ./docks -run TestMinDocks` |
| 2 | `AssignDocks` | Give every booking a dock number from 1 up, using exactly `MinDocks` docks | `go test ./docks -run TestAssign` |
| 3 | `PeakWindow` | Return the time window when the most docks are busy | `go test ./docks -run TestPeak` |
| 4 (stretch) | think, don't code | One dock closes for repairs 12:00 to 14:00. How does your answer change? Write your idea in `NOTES.md`. | none |

Before you code, write down on paper:
- What is the answer for the 4 bookings in `TestMinDocks/tiny`? Work it by hand.
- How fast is your idea if there are 100,000 bookings? (`data/bookings_large.csv` has 20,000; the test times out if you are slow.)

## Break (0:55 to 1:05)

Walk away from the screen.

## Part 2: Packing (1:05 to 1:35)

Open `packing/packing.go`. Containers hold a fixed volume. Shipments have volumes.

| Level | Function | Goal |
|---|---|---|
| 1 | `BiggestFirst` | Sort biggest first; put each shipment in the first container it fits, else open a new one. Return the number of containers. |
| 2 | `LowerBound` | The fewest containers that could ever be possible (hint: total volume) |
| 3 | `Counterexample` | Return a list of shipments where `BiggestFirst` uses MORE containers than the true best. The test checks it with a brute-force solver. |

Then explain out loud, in 2 sentences, why "biggest first" can lose.

## Part 3: Product case (1:35 to 2:00)

No code. Open `CASE.md`.

## Hints

`HINTS.md` has one hint per level, hidden behind a heading. Only read the one you need.
