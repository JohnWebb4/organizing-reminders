package main

import (
	"math"
	"sort"
	"time"
)

const (
	maxRefinePasses = 100
	epsilon         = 1e-9
)

// Task is one occurrence of a reminder. It becomes due on Due and may be done on
// any day up to and including Deadline. Deadline is the day before the next
// occurrence, so a task never laps into the next interval.
type Task struct {
	Reminder *Reminder
	Due      time.Time
	Deadline time.Time
}

// WindowDays is the number of days the task may be done on.
func (t Task) WindowDays() int { return int(t.Deadline.Sub(t.Due).Hours()/24) + 1 }

// Assignment is a task placed on the day it will actually be done.
type Assignment struct {
	Task Task
	Day  time.Time
}

// nominalSpanDays is a lower bound on the days between occurrences, used for the
// last occurrence in the horizon, which has no following occurrence to measure to.
func nominalSpanDays(rr *RRule) int {
	if rr == nil {
		return 1
	}
	interval := rr.Interval
	if interval < 1 {
		interval = 1
	}
	switch RRuleFrequency(rr.Freq) {
	case FREQ_DAILY:
		return interval
	case FREQ_WEEKLY:
		if len(rr.ByDay) > 1 {
			return 1 // several hits per week; gap is unknown without a next occurrence
		}
		return 7 * interval
	case FREQ_MONTHLY:
		return 28 * interval
	case FREQ_YEARLY:
		return 365 * interval
	}
	return 1
}

// BuildTasks expands reminders into tasks over [windowStart, windowEnd]. Each task's
// window runs from its due date to the day before the reminder's next occurrence,
// clamped to windowEnd. One-time reminders have a one-day window.
func BuildTasks(reminders []*Reminder, windowStart, windowEnd time.Time) []Task {
	// Look past windowEnd so the last in-window occurrence can see its successor.
	lookahead := windowEnd.AddDate(2, 0, 0)

	var tasks []Task
	for _, rem := range reminders {
		occs := rem.Occurrences(windowStart, lookahead)
		sort.Slice(occs, func(i, j int) bool { return occs[i].Before(occs[j]) })

		// Drop duplicate days so a repeated date can't create an empty window.
		uniq := occs[:0]
		for _, o := range occs {
			if len(uniq) == 0 || !o.Equal(uniq[len(uniq)-1]) {
				uniq = append(uniq, o)
			}
		}
		occs = uniq

		for i, due := range occs {
			if due.After(windowEnd) {
				break
			}
			var deadline time.Time
			switch {
			case rem.RRule == nil:
				deadline = due
			case i+1 < len(occs):
				deadline = occs[i+1].AddDate(0, 0, -1)
			default:
				deadline = due.AddDate(0, 0, nominalSpanDays(rem.RRule)-1)
			}
			if deadline.After(windowEnd) {
				deadline = windowEnd
			}
			if deadline.Before(due) {
				deadline = due
			}
			tasks = append(tasks, Task{Reminder: rem, Due: due, Deadline: deadline})
		}
	}
	return tasks
}

// dayCapacity is how much work a day can absorb relative to a weekday.
func dayCapacity(day time.Time, weekendWeight float64) float64 {
	if wd := day.Weekday(); wd == time.Saturday || wd == time.Sunday {
		return weekendWeight
	}
	return 1
}

// DueAssignments places every task on its due date (the unoptimized schedule).
func DueAssignments(tasks []Task) []Assignment {
	out := make([]Assignment, len(tasks))
	for i, t := range tasks {
		out[i] = Assignment{Task: t, Day: t.Due}
	}
	return out
}

// Schedule picks the day each task is done so that load (tasks / day capacity) is as
// even as possible, without moving any task outside its [Due, Deadline] window.
//
// It minimizes the sum of count²/capacity over days. With capacity 1 everywhere this
// is the sum of squared counts, i.e. variance. A capacity of 2 makes a day absorb
// about twice the tasks before it looks as busy as a weekday.
func Schedule(tasks []Task, windowStart, windowEnd time.Time, weekendWeight float64) []Assignment {
	nDays := int(windowEnd.Sub(windowStart).Hours()/24) + 1
	caps := make([]float64, nDays)
	for i := range caps {
		caps[i] = dayCapacity(windowStart.AddDate(0, 0, i), weekendWeight)
	}
	dayIdx := func(t time.Time) int { return int(t.Sub(windowStart).Hours() / 24) }

	lo := make([]int, len(tasks))
	hi := make([]int, len(tasks))
	for i, t := range tasks {
		lo[i], hi[i] = dayIdx(t.Due), dayIdx(t.Deadline)
	}

	// Most constrained tasks first, so flexible ones fill around the fixed load.
	order := make([]int, len(tasks))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		wa, wb := hi[order[a]]-lo[order[a]], hi[order[b]]-lo[order[b]]
		if wa != wb {
			return wa < wb
		}
		return lo[order[a]] < lo[order[b]]
	})

	counts := make([]int, nDays)
	assigned := make([]int, len(tasks))

	// Seed: put each task on the day where adding it costs least.
	for _, i := range order {
		best := lo[i]
		bestCost := math.Inf(1)
		for d := lo[i]; d <= hi[i]; d++ {
			cost := float64(2*counts[d]+1) / caps[d]
			if cost < bestCost-epsilon {
				best, bestCost = d, cost
			}
		}
		assigned[i] = best
		counts[best]++
	}

	// Refine: move a task whenever that lowers the total cost.
	for pass := 0; pass < maxRefinePasses; pass++ {
		moved := false
		for _, i := range order {
			from := assigned[i]
			removeGain := float64(2*counts[from]-1) / caps[from]
			best, bestDelta := from, -epsilon
			for d := lo[i]; d <= hi[i]; d++ {
				if d == from {
					continue
				}
				delta := float64(2*counts[d]+1)/caps[d] - removeGain
				if delta < bestDelta {
					best, bestDelta = d, delta
				}
			}
			if best != from {
				counts[from]--
				counts[best]++
				assigned[i] = best
				moved = true
			}
		}
		if !moved {
			break
		}
	}

	out := make([]Assignment, len(tasks))
	for i, t := range tasks {
		out[i] = Assignment{Task: t, Day: windowStart.AddDate(0, 0, assigned[i])}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Day.Before(out[b].Day) })
	return out
}

// LoadStats summarizes per-day load (tasks / day capacity) across every day in the window,
// including days with nothing scheduled.
type LoadStats struct {
	Days          int
	Mean          float64
	StdDev        float64
	Within1StdDev int // days with |load-mean| <= StdDev
	Above1StdDev  int // days with load > mean+StdDev
	MaxCount      int
}

// calcLoadStats computes load statistics for assignments over [windowStart, windowEnd].
func calcLoadStats(as []Assignment, windowStart, windowEnd time.Time, weekendWeight float64) LoadStats {
	nDays := int(windowEnd.Sub(windowStart).Hours()/24) + 1
	counts := make([]int, nDays)
	for _, a := range as {
		if i := int(a.Day.Sub(windowStart).Hours() / 24); i >= 0 && i < nDays {
			counts[i]++
		}
	}

	loads := make([]float64, nDays)
	sum := 0.0
	maxCount := 0
	for i, c := range counts {
		loads[i] = float64(c) / dayCapacity(windowStart.AddDate(0, 0, i), weekendWeight)
		sum += loads[i]
		if c > maxCount {
			maxCount = c
		}
	}
	mean := sum / float64(nDays)
	variance := 0.0
	for _, l := range loads {
		variance += (l - mean) * (l - mean)
	}
	std := math.Sqrt(variance / float64(nDays))

	st := LoadStats{Days: nDays, Mean: mean, StdDev: std, MaxCount: maxCount}
	for _, l := range loads {
		if math.Abs(l-mean) <= std+epsilon {
			st.Within1StdDev++
		}
		if l > mean+std+epsilon {
			st.Above1StdDev++
		}
	}
	return st
}
