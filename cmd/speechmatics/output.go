package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// isTerminal reports whether stdout is connected to a terminal device.
func isTerminal() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// outputJSON marshals v as indented JSON and writes it to stdout.
// Returns an error if JSON marshaling fails.
func outputJSON(v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintln(os.Stdout, string(data))
	return nil
}

// printTable prints a formatted text table to stdout. Column widths are
// calculated from both the header labels and the row data so that every
// column is wide enough for its longest value.
func printTable(headers []string, rows [][]string) {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	// Build format string with padding.
	fmtParts := make([]string, len(widths))
	for i, w := range widths {
		fmtParts[i] = fmt.Sprintf("%%-%ds", w)
	}
	fmtStr := strings.Join(fmtParts, "  ")

	// Print header row.
	headerVals := make([]interface{}, len(headers))
	for i, h := range headers {
		headerVals[i] = h
	}
	_, _ = fmt.Fprintf(os.Stdout, fmtStr+"\n", headerVals...)

	// Print separator.
	sepParts := make([]interface{}, len(widths))
	for i, w := range widths {
		sepParts[i] = strings.Repeat("-", w)
	}
	_, _ = fmt.Fprintf(os.Stdout, fmtStr+"\n", sepParts...)

	// Print data rows.
	for _, row := range rows {
		rowVals := make([]interface{}, len(widths))
		for i := range widths {
			if i < len(row) {
				rowVals[i] = row[i]
			} else {
				rowVals[i] = ""
			}
		}
		_, _ = fmt.Fprintf(os.Stdout, fmtStr+"\n", rowVals...)
	}
}

// printStatus prints a status or progress message to stderr. The message
// is suppressed when flagQuiet is set or when stdout is not a terminal.
func printStatus(format string, args ...interface{}) {
	if flagQuiet || !isTerminal() {
		return
	}
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// printVerboseLog prints a debug message to stderr, prefixed with "[DEBUG] ".
// The message is only printed when flagVerbose is set.
func printVerboseLog(format string, args ...interface{}) {
	if !flagVerbose {
		return
	}
	fmt.Fprintf(os.Stderr, "[DEBUG] "+format+"\n", args...)
}

// outputResult dispatches output based on the global flagOutput setting.
// When flagOutput is "json", v is marshaled as JSON to stdout. Otherwise
// textFn is called to produce human-readable output.
func outputResult(v interface{}, textFn func()) {
	if flagOutput == "json" {
		_ = outputJSON(v)
		return
	}
	textFn()
}

// printPartial prints text for a real-time partial transcript. In a terminal
// it uses a carriage return prefix so successive partials overwrite each other
// on the same line. No trailing newline is emitted.
func printPartial(text string) {
	if isTerminal() {
		_, _ = fmt.Fprintf(os.Stdout, "\r%s", text)
	} else {
		_, _ = fmt.Fprint(os.Stdout, text)
	}
}

// printFinal prints text for a real-time final transcript, followed by a newline.
func printFinal(text string) {
	_, _ = fmt.Fprintln(os.Stdout, text)
}
