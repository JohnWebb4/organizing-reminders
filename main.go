package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const DAYS_LIMIT = 20

func main() {
	outPath := flag.String("o", "schedule.md", "path of the markdown schedule to write")
	weekendWeight := flag.Float64("weekend-weight", 2, "how many times more work a Saturday/Sunday can absorb than a weekday (1 = treat all days equally)")
	suggest := flag.Bool("suggest", false, "also run the A* search that suggests changes to the reminders' recurrence")
	flag.Parse()
	if *weekendWeight <= 0 {
		fmt.Fprintln(os.Stderr, "-weekend-weight must be greater than 0")
		os.Exit(1)
	}
	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: organizing-reminders [-o schedule.md] <folder>")
		os.Exit(1)
	}
	folder := flag.Arg(0)

	matches, err := filepath.Glob(filepath.Join(folder, "*.ics"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var reminders []*Reminder
	for _, path := range matches {
		rem, err := parseICS(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: skipping %s: %v\n", path, err)
			continue
		}
		if rem.Status != "COMPLETED" {
			reminders = append(reminders, rem)
		}
	}

	fmt.Printf("Loaded %d reminders\n\n", len(reminders))

	// Build day → reminders map over the next year.
	now := time.Now().UTC()
	windowStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	windowEnd := windowStart.AddDate(1, 0, 0)

	dayMap := make(map[string][]*Reminder)
	for _, rem := range reminders {
		for _, occ := range rem.Occurrences(windowStart, windowEnd) {
			key := occ.Format(time.DateOnly)
			dayMap[key] = append(dayMap[key], rem)
		}
	}

	// Level the load: each occurrence may slip forward, but never past the day before its next occurrence.
	tasks := BuildTasks(reminders, windowStart, windowEnd)
	leveled := Schedule(tasks, windowStart, windowEnd, *weekendWeight)
	before := calcLoadStats(DueAssignments(tasks), windowStart, windowEnd, *weekendWeight)
	after := calcLoadStats(leveled, windowStart, windowEnd, *weekendWeight)

	if err := writeScheduleMarkdown(*outPath, leveled, windowStart, windowEnd); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not write %s: %v\n", *outPath, err)
	} else {
		fmt.Printf("Wrote %s\n\n", *outPath)
	}

	fmt.Printf("Daily load, all %d days (weekend weight %.1f; load = reminders / weight):\n", after.Days, *weekendWeight)
	fmt.Printf("  %-9s mean %.2f  stddev %.2f  busiest day %d  days above +1 stddev %d  within 1 stddev %d (%.1f%%)\n",
		"on due:", before.Mean, before.StdDev, before.MaxCount, before.Above1StdDev, before.Within1StdDev, 100*float64(before.Within1StdDev)/float64(before.Days))
	fmt.Printf("  %-9s mean %.2f  stddev %.2f  busiest day %d  days above +1 stddev %d  within 1 stddev %d (%.1f%%)\n\n",
		"leveled:", after.Mean, after.StdDev, after.MaxCount, after.Above1StdDev, after.Within1StdDev, 100*float64(after.Within1StdDev)/float64(after.Days))

	// Sort days by descending occurrence count.
	type dayStat struct {
		day   string
		count int
	}
	stats := make([]dayStat, 0, len(dayMap))
	for day, rems := range dayMap {
		stats = append(stats, dayStat{day, len(rems)})
	}
	sort.Slice(stats, func(i, j int) bool {
		if stats[i].count != stats[j].count {
			return stats[i].count > stats[j].count
		}
		return stats[i].day < stats[j].day
	})

	// Print top x busiest days.
	limit := DAYS_LIMIT
	if len(stats) < DAYS_LIMIT {
		limit = len(stats)
	}
	fmt.Printf("Top %d busiest days:\n", limit)
	for _, s := range stats[:limit] {
		fmt.Printf("  %s — %d reminders\n", s.day, s.count)
	}

	// Calculate and print distribution statistics.
	counts := make([]int, len(stats))
	for i, s := range stats {
		counts[i] = s.count
	}
	ds := calcStats(counts)
	fmt.Printf("\nDistribution statistics (%d days with reminders):\n", ds.Total)
	fmt.Printf("  Mean:   %.2f reminders/day\n", ds.Mean)
	fmt.Printf("  Median: %.2f reminders/day\n", ds.Median)
	fmt.Printf("  Mode:   %d reminders/day\n", ds.Mode)
	fmt.Printf("  StdDev: %.2f\n", ds.StdDev)
	fmt.Printf("  Within 1 StdDev (%.2f–%.2f): %d days (%.1f%%)\n",
		ds.Mean-ds.StdDev, ds.Mean+ds.StdDev,
		ds.Within1StdDev, 100*float64(ds.Within1StdDev)/float64(ds.Total))
	fmt.Printf("  Within 2 StdDev (%.2f–%.2f): %d days (%.1f%%)\n",
		ds.Mean-2*ds.StdDev, ds.Mean+2*ds.StdDev,
		ds.Within2StdDev, 100*float64(ds.Within2StdDev)/float64(ds.Total))
	fmt.Printf("  Within 3 StdDev (%.2f–%.2f): %d days (%.1f%%)\n",
		ds.Mean-3*ds.StdDev, ds.Mean+3*ds.StdDev,
		ds.Within3StdDev, 100*float64(ds.Within3StdDev)/float64(ds.Total))

	if !*suggest {
		return
	}

	// A* optimization: find shifts that minimize days above mean+stddev.
	fmt.Printf("\nRunning A* optimization...\n")
	suggestions, optimizedCounts := Optimize(reminders, windowStart, windowEnd)

	if len(suggestions) == 0 {
		fmt.Println("Schedule is already well-distributed — no changes suggested.")
	} else {
		fmt.Printf("\nOptimization suggestions (%d change(s)):\n", len(suggestions))
		for _, s := range suggestions {
			fmt.Printf("  %q: %s → %s\n", s.Reminder.Summary, s.From, s.To)
		}

		var optVals []int
		for _, c := range optimizedCounts {
			if c > 0 {
				optVals = append(optVals, int(c))
			}
		}
		if len(optVals) > 0 {
			od := calcStats(optVals)
			fmt.Printf("\nProjected distribution (%d days with reminders):\n", od.Total)
			fmt.Printf("  Mean:   %.2f reminders/day\n", od.Mean)
			fmt.Printf("  StdDev: %.2f\n", od.StdDev)
			fmt.Printf("  Within 1 StdDev (%.2f–%.2f): %d days (%.1f%%)\n",
				od.Mean-od.StdDev, od.Mean+od.StdDev,
				od.Within1StdDev, 100*float64(od.Within1StdDev)/float64(od.Total))
		}
	}
}
