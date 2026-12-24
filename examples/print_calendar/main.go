// Port of ref/rich/examples/print_calendar.py
//
// Builds calendar layout using Columns and Tables.
// Usage:
// go run ./examples/print_calendar [YEAR]
// Example:
// go run ./examples/print_calendar 2021
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	rich "github.com/chhongzh/go-rich"
)

var monthNames = []string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

// dayNames is ordered Monday first, matching calendar.Calendar().iterweekdays().
var dayNames = []string{
	"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday",
}

// monthDaysCalendar mirrors calendar.Calendar.monthdayscalendar: each week is
// a 7 element slice starting on Monday, with 0 for days outside the month.
func monthDaysCalendar(year, month int) [][]int {
	first := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	// Go's Weekday has Sunday as 0; convert to Monday = 0 .. Sunday = 6.
	firstWeekday := (int(first.Weekday()) + 6) % 7
	daysInMonth := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()

	weeks := make([][]int, 0, 6)
	week := make([]int, 7)
	day := 1
	for index := firstWeekday; index < 7; index++ {
		week[index] = day
		day++
	}
	weeks = append(weeks, week)
	for day <= daysInMonth {
		week = make([]int, 7)
		for index := 0; index < 7 && day <= daysInMonth; index++ {
			week[index] = day
			day++
		}
		weeks = append(weeks, week)
	}
	return weeks
}

func printCalendar(year int) {
	today := time.Now()
	todayTuple := [3]int{today.Day(), int(today.Month()), today.Year()}

	tables := make([]rich.RenderableType, 0, 12)
	for month := 1; month <= 12; month++ {
		table := rich.NewTable(
			rich.WithTableTitle(fmt.Sprintf("%s %d", monthNames[month-1], year)),
			rich.WithTableStyle("green"),
			rich.WithTableBox(rich.SIMPLE_HEAVY),
			rich.WithTablePadding(0),
		)

		for _, weekDay := range dayNames {
			table.AddColumn(
				weekDay[:3],
				rich.WithColumnJustify(rich.JustifyRight),
			)
		}

		monthDays := monthDaysCalendar(year, month)
		for _, weekdays := range monthDays {
			days := make([]rich.RenderableType, 0, 7)
			for index, day := range weekdays {
				label := ""
				if day != 0 {
					label = strconv.Itoa(day)
				}
				dayLabel := rich.NewText(label, rich.WithTextStyle("magenta"))
				if index == 5 || index == 6 {
					dayLabel.Stylize("blue")
				}
				if day != 0 && [3]int{day, month, year} == todayTuple {
					dayLabel.Stylize("white on dark_red")
				}
				days = append(days, dayLabel)
			}
			table.AddRow(days...)
		}

		tables = append(tables, rich.NewAlignCenter(table))
	}

	console := rich.NewConsole()
	columns := rich.NewColumns(
		tables,
		rich.WithColumnsPadding(1),
		rich.WithColumnsExpand(true),
	)
	console.Rule(strconv.Itoa(year))
	console.Print()
	console.Print(columns)
	console.Rule(strconv.Itoa(year))
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: print_calendar [-h] year")
		os.Exit(2)
	}
	year, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "print_calendar: error: argument year: invalid int value: '%s'\n", os.Args[1])
		os.Exit(2)
	}
	printCalendar(year)
}
