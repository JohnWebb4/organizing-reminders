package main

import (
	"testing"
	"time"
)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func weekly(summary, dtStart string) *Reminder {
	return &Reminder{Summary: summary, DtStart: dtStart, RRule: &RRule{Freq: "WEEKLY", Interval: 1}}
}

func TestBuildTasks_WindowStopsBeforeNextOccurrence(t *testing.T) {
	start := date(2026, 12, 7) // Monday
	end := start.AddDate(0, 0, 20)
	tasks := BuildTasks([]*Reminder{weekly("Water plants", "20261207")}, start, end)

	if len(tasks) != 3 {
		t.Fatalf("got %d tasks, want 3", len(tasks))
	}
	for i, task := range tasks {
		if got := task.WindowDays(); got != 7 && !task.Deadline.Equal(end) {
			t.Errorf("task %d window = %d days, want 7", i, got)
		}
		if i+1 < len(tasks) && !task.Deadline.Before(tasks[i+1].Due) {
			t.Errorf("task %d deadline %v laps next due %v", i, task.Deadline, tasks[i+1].Due)
		}
	}
}

func TestBuildTasks_OneTimeStaysPut(t *testing.T) {
	start := date(2026, 12, 7)
	r := &Reminder{Summary: "Dentist", DtStart: "20261210"}
	tasks := BuildTasks([]*Reminder{r}, start, start.AddDate(0, 0, 30))
	if len(tasks) != 1 || tasks[0].WindowDays() != 1 {
		t.Fatalf("got %+v, want one task with a 1-day window", tasks)
	}
}

func TestSchedule_SpreadsMondayPileUp(t *testing.T) {
	start := date(2026, 12, 7) // Monday
	end := start.AddDate(0, 0, 13)
	var rems []*Reminder
	for i := 0; i < 10; i++ {
		rems = append(rems, weekly("chore", "20261207"))
	}
	tasks := BuildTasks(rems, start, end)

	before := calcLoadStats(DueAssignments(tasks), start, end, 1)
	got := Schedule(tasks, start, end, 1)
	after := calcLoadStats(got, start, end, 1)

	if after.StdDev >= before.StdDev {
		t.Errorf("stddev did not improve: before %.2f, after %.2f", before.StdDev, after.StdDev)
	}
	if after.MaxCount > 2 {
		t.Errorf("busiest day has %d tasks, want <= 2 (20 tasks over 14 days)", after.MaxCount)
	}
}

func TestSchedule_NeverLeavesWindow(t *testing.T) {
	start := date(2026, 12, 7)
	end := start.AddDate(0, 0, 60)
	rems := []*Reminder{
		weekly("a", "20261207"),
		weekly("b", "20261208"),
		{Summary: "monthly", DtStart: "20261207", RRule: &RRule{Freq: "MONTHLY", Interval: 1}},
		{Summary: "once", DtStart: "20261220"},
	}
	for _, a := range Schedule(BuildTasks(rems, start, end), start, end, 2) {
		if a.Day.Before(a.Task.Due) || a.Day.After(a.Task.Deadline) {
			t.Errorf("%s due %v placed on %v, outside deadline %v", a.Task.Reminder.Summary, a.Task.Due, a.Day, a.Task.Deadline)
		}
	}
}

func TestSchedule_FavorsWeekends(t *testing.T) {
	start := date(2026, 12, 7) // Monday; one full week
	end := start.AddDate(0, 0, 6)
	var rems []*Reminder
	for i := 0; i < 9; i++ {
		rems = append(rems, weekly("chore", "20261207"))
	}
	got := Schedule(BuildTasks(rems, start, end), start, end, 2)

	perDay := map[time.Weekday]int{}
	for _, a := range got {
		perDay[a.Day.Weekday()]++
	}
	// 9 tasks over capacity 5 weekdays + 2*2 weekend = 9 → one task per unit capacity.
	if perDay[time.Saturday] != 2 || perDay[time.Sunday] != 2 || perDay[time.Monday] != 1 {
		t.Errorf("unexpected distribution: %v", perDay)
	}
}
