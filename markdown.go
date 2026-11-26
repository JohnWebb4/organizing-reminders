package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// writeScheduleMarkdown writes a markdown report of what to do on which day.
// Tasks done after their due date are annotated with the date they were due.
func writeScheduleMarkdown(path string, assignments []Assignment, windowStart, windowEnd time.Time) error {
	dayMap := make(map[string][]Assignment)
	for _, a := range assignments {
		key := a.Day.Format(time.DateOnly)
		dayMap[key] = append(dayMap[key], a)
	}

	days := make([]string, 0, len(dayMap))
	for day := range dayMap {
		days = append(days, day)
	}
	sort.Strings(days)

	var b strings.Builder
	fmt.Fprintf(&b, "# Reminder schedule\n\n")
	fmt.Fprintf(&b, "Window: %s to %s. %d days with reminders, %d occurrences.\n\n",
		windowStart.Format(time.DateOnly), windowEnd.Format(time.DateOnly), len(days), len(assignments))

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
		as := append([]Assignment(nil), dayMap[day]...)
		sort.SliceStable(as, func(i, j int) bool { return as[i].Task.Reminder.Summary < as[j].Task.Reminder.Summary })
		fmt.Fprintf(&b, "\n### %s (%s) — %d reminders\n\n", day, weekday(day), len(as))
		for _, a := range as {
			fmt.Fprintf(&b, "- %s — %s", a.Task.Reminder.Summary, a.Task.Reminder.RRule.Describe())
			if !a.Day.Equal(a.Task.Due) {
				fmt.Fprintf(&b, " (due %s %s)", a.Task.Due.Format("Mon"), a.Task.Due.Format(time.DateOnly))
			}
			b.WriteString("\n")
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
