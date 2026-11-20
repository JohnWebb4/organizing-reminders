package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// writeScheduleMarkdown writes a markdown report of which reminders occur on which day.
func writeScheduleMarkdown(path string, dayMap map[string][]*Reminder, windowStart, windowEnd time.Time) error {
	days := make([]string, 0, len(dayMap))
	total := 0
	for day, rems := range dayMap {
		days = append(days, day)
		total += len(rems)
	}
	sort.Strings(days)

	var b strings.Builder
	fmt.Fprintf(&b, "# Reminder schedule\n\n")
	fmt.Fprintf(&b, "Window: %s to %s. %d days with reminders, %d occurrences.\n\n",
		windowStart.Format(time.DateOnly), windowEnd.Format(time.DateOnly), len(days), total)

	busiest := make([]string, len(days))
	copy(busiest, days)
	sort.SliceStable(busiest, func(i, j int) bool {
		return len(dayMap[busiest[i]]) > len(dayMap[busiest[j]])
	})
	if len(busiest) > DAYS_LIMIT {
		busiest = busiest[:DAYS_LIMIT]
	}
	fmt.Fprintf(&b, "## Busiest days\n\n| Date | Weekday | Reminders |\n| --- | --- | --- |\n")
	for _, day := range busiest {
		fmt.Fprintf(&b, "| %s | %s | %d |\n", day, weekday(day), len(dayMap[day]))
	}

	fmt.Fprintf(&b, "\n## Day by day\n")
	for _, day := range days {
		rems := append([]*Reminder(nil), dayMap[day]...)
		sort.SliceStable(rems, func(i, j int) bool { return rems[i].Summary < rems[j].Summary })
		fmt.Fprintf(&b, "\n### %s (%s) — %d reminders\n\n", day, weekday(day), len(rems))
		for _, rem := range rems {
			fmt.Fprintf(&b, "- %s — %s\n", rem.Summary, rem.RRule.Describe())
		}
	}

	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func weekday(day string) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return ""
	}
	return t.Format("Mon")
}
