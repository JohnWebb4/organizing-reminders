# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A Go CLI tool that parses Apple Reminders exported as ICS files and builds a daily to-do schedule over the next year. Each occurrence may slip forward from its due date, but never past the day before its next occurrence, so the daily load stays within about one standard deviation of the mean. Weekends can absorb more work than weekdays.

## Commands

```bash
# Run the program (pass path to folder containing .ics files)
go run . ./reminders

# Flags (before the folder): -o schedule.md, -weekend-weight 2 (1 = all days equal), -suggest (run A* recurrence suggestions)
go run . -weekend-weight 3 -o out.md ./reminders

# Build
go build ./

# Test
go test ./

# Run a single test
go test -run TestName ./
```

## Architecture

- `main.go` — entry point; accepts a folder path as the first argument, wires the pipeline, prints before/after load stats
- `reminder.go`, `time.go` — ICS parsing and recurrence expansion (`Reminder.Occurrences`, `findOccurrences`)
- `schedule.go` — the scheduler. `BuildTasks` gives each occurrence a window `[Due, Deadline]` (Deadline = day before the next occurrence; one-time reminders get a 1-day window). `Schedule` places each task on a day in its window to minimize `sum(count²/capacity)`, where capacity is 1 on weekdays and `-weekend-weight` on Sat/Sun. `calcLoadStats` reports mean/stddev of load over every day in the window, empty days included.
- `markdown.go` — writes `schedule.md` from the leveled assignments (busiest days table + day-by-day list); items done after their due date are tagged `(due Mon YYYY-MM-DD)`; path overridable with `-o`
- `stats.go` — `calcStats` distribution statistics (counted over days that have reminders)
- `optimizer.go` — optional A* search that suggests changes to the recurrence itself (shift weekday, day of month, ...); only runs with `-suggest`
- `reminders/` — sample ICS files exported from Apple Reminders (not source code)

Pipeline:
1. Parse ICS files from the given folder (completed reminders are skipped)
2. `BuildTasks`: expand each recurring reminder into tasks with due/deadline windows over the next year
3. `Schedule`: level the load, with forward-only slips that never lap the next occurrence
4. Print the busiest days, distribution stats, and before/after load stats; write `schedule.md`
5. With `-suggest`, also run the A* recurrence optimizer

When Go's default build cache is not writable (e.g. in a sandbox), set `GOCACHE` to a temp directory.
