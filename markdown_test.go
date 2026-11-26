package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRRuleDescribe(t *testing.T) {
	tests := []struct {
		name string
		rule *RRule
		want string
	}{
		{"one-time", nil, "one-time"},
		{"yearly", &RRule{Freq: "YEARLY", Interval: 1}, "every year"},
		{"weekly byday", &RRule{Freq: "WEEKLY", Interval: 1, ByDay: []string{"SU", "WE"}}, "every week on SU, WE"},
		{"monthly setpos", &RRule{Freq: "MONTHLY", Interval: 6, ByDay: []string{"SU"}, BySetPos: 1}, "every 6 months on SU (setpos 1)"},
	}
	for _, tt := range tests {
		if got := tt.rule.Describe(); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestWriteScheduleMarkdown(t *testing.T) {
	a := &Reminder{Summary: "Water plants", RRule: &RRule{Freq: "WEEKLY", Interval: 1}}
	b := &Reminder{Summary: "Pay rent"}
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	day2 := start.AddDate(0, 0, 1)
	assignments := []Assignment{
		{Task: Task{Reminder: a, Due: day2, Deadline: day2}, Day: day2},
		{Task: Task{Reminder: a, Due: start, Deadline: day2}, Day: start},
		{Task: Task{Reminder: b, Due: start.AddDate(0, 0, -1), Deadline: start}, Day: start},
	}
	path := filepath.Join(t.TempDir(), "schedule.md")
	if err := writeScheduleMarkdown(path, assignments, start, start.AddDate(1, 0, 0)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)

	for _, want := range []string{
		"### 2026-12-01 (Tue) — 2 reminders",
		"- Pay rent — one-time (due Mon 2026-11-30)",
		"- Water plants — every week",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Index(got, "### 2026-12-01") > strings.Index(got, "### 2026-12-02") {
		t.Errorf("days not chronological:\n%s", got)
	}
}
