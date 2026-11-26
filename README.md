# Organizing Reminders

## Problem

I use recurring reminders a lot. Sometimes a lot of events occur on the same day. Need way to reduce the clutter.

## Solution

1. Export reminders to ICS files
2. Parse ICS files
3. Map event occurences over the next year
4. Give each occurrence a window: it may be done any day from its due date up to the day before its next occurrence (a weekly reminder never spills into next week's slot; one-time reminders stay put)
5. Level the load: pick a day in each window so the number of reminders per day stays close to the mean. Saturday and Sunday can absorb more work than weekdays
6. Print the busiest days, distribution statistics, and the daily load before and after leveling
7. Write `schedule.md` listing what to do each day in chronological order (override the path with `-o`). Items done after their due date are tagged `(due Mon 2026-11-30)`
8. Optionally run with `-suggest` to also get A* suggestions for changing a reminder's recurrence

## Setup

1. Clone this repository `git clone git@github.com:JohnWebb4/organizing-reminders.git` 
2. Export your reminders to ICS files.
  - For Apple reminders,
    1. Create a shortcut
    2. Add "Find Reminder" input
    3. Add "Save File" output with "Reminders" type
    4. Run program
    5. When prompted for save location save to "reminders" folder in this repository
3. Run program. 1st Argument is path to folder `go run main.go ./reminders`
4. Great success

## Flags

Flags go before the folder, e.g. `go run . -weekend-weight 3 ./reminders`.

| Flag | Default | Meaning |
| --- | --- | --- |
| `-o` | `schedule.md` | Path of the markdown schedule to write |
| `-weekend-weight` | `2` | How many times more work a Saturday or Sunday absorbs than a weekday. `1` treats all days equally |
| `-suggest` | off | Also run the A* search that suggests changes to reminders' recurrence |
