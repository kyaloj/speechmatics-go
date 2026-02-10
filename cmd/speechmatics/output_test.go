package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

// captureStdout replaces os.Stdout with a pipe, calls fn, and returns
// everything written to stdout during the call.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() failed: %v", err)
	}
	os.Stdout = w

	fn()

	w.Close()
	var buf bytes.Buffer
	io.Copy(&buf, r)
	os.Stdout = old
	return buf.String()
}

// captureStderr replaces os.Stderr with a pipe, calls fn, and returns
// everything written to stderr during the call.
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() failed: %v", err)
	}
	os.Stderr = w

	fn()

	w.Close()
	var buf bytes.Buffer
	io.Copy(&buf, r)
	os.Stderr = old
	return buf.String()
}

func TestOutputJSON(t *testing.T) {
	type sample struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	v := sample{Name: "test-item", Count: 42}

	output := captureStdout(t, func() {
		err := outputJSON(v)
		if err != nil {
			t.Fatalf("outputJSON returned unexpected error: %v", err)
		}
	})

	// Verify it is valid JSON.
	var decoded sample
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &decoded); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, output)
	}

	if decoded.Name != "test-item" {
		t.Errorf("expected name %q, got %q", "test-item", decoded.Name)
	}
	if decoded.Count != 42 {
		t.Errorf("expected count %d, got %d", 42, decoded.Count)
	}

	// Verify indentation (MarshalIndent with two-space indent).
	if !strings.Contains(output, "  \"name\"") {
		t.Errorf("expected indented JSON output, got: %s", output)
	}
}

func TestOutputJSON_Error(t *testing.T) {
	// Channels cannot be marshaled to JSON.
	ch := make(chan int)
	err := outputJSON(ch)
	if err == nil {
		t.Fatal("expected error when marshaling a channel, got nil")
	}
}

func TestPrintTable(t *testing.T) {
	headers := []string{"ID", "STATUS", "LANGUAGE"}
	rows := [][]string{
		{"abc123", "running", "en"},
		{"def456", "done", "fr"},
	}

	output := captureStdout(t, func() {
		printTable(headers, rows)
	})

	// Verify all header values are present.
	for _, h := range headers {
		if !strings.Contains(output, h) {
			t.Errorf("expected header %q in output, not found.\noutput: %s", h, output)
		}
	}

	// Verify all cell values are present.
	for _, row := range rows {
		for _, cell := range row {
			if !strings.Contains(output, cell) {
				t.Errorf("expected cell value %q in output, not found.\noutput: %s", cell, output)
			}
		}
	}

	// Verify separator line with dashes exists.
	lines := strings.Split(output, "\n")
	if len(lines) < 2 {
		t.Fatalf("expected at least 2 lines in table output, got %d", len(lines))
	}
	if !strings.Contains(lines[1], "---") {
		t.Errorf("expected separator line with dashes, got: %q", lines[1])
	}

	// Verify we have a header line, separator line, and one line per row.
	// lines includes trailing empty string from final newline.
	expectedLines := 1 + 1 + len(rows) // header + separator + data rows
	nonEmpty := 0
	for _, l := range lines {
		if l != "" {
			nonEmpty++
		}
	}
	if nonEmpty != expectedLines {
		t.Errorf("expected %d non-empty lines, got %d\noutput: %s", expectedLines, nonEmpty, output)
	}
}

func TestPrintVerboseLog_Enabled(t *testing.T) {
	oldVerbose := flagVerbose
	flagVerbose = true
	defer func() { flagVerbose = oldVerbose }()

	output := captureStderr(t, func() {
		printVerboseLog("hello %s", "world")
	})

	if !strings.HasPrefix(output, "[DEBUG] ") {
		t.Errorf("expected output to start with \"[DEBUG] \", got: %q", output)
	}
	if !strings.Contains(output, "hello world") {
		t.Errorf("expected output to contain \"hello world\", got: %q", output)
	}
}

func TestPrintVerboseLog_Disabled(t *testing.T) {
	oldVerbose := flagVerbose
	flagVerbose = false
	defer func() { flagVerbose = oldVerbose }()

	output := captureStderr(t, func() {
		printVerboseLog("should not appear")
	})

	if output != "" {
		t.Errorf("expected no output when flagVerbose is false, got: %q", output)
	}
}

func TestOutputResult_JSON(t *testing.T) {
	oldOutput := flagOutput
	flagOutput = "json"
	defer func() { flagOutput = oldOutput }()

	type payload struct {
		Status string `json:"status"`
	}
	v := payload{Status: "ok"}

	textFnCalled := false
	output := captureStdout(t, func() {
		outputResult(v, func() {
			textFnCalled = true
		})
	})

	if textFnCalled {
		t.Error("textFn should not be called when flagOutput is \"json\"")
	}

	// Verify JSON output.
	var decoded payload
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &decoded); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, output)
	}
	if decoded.Status != "ok" {
		t.Errorf("expected status %q, got %q", "ok", decoded.Status)
	}
}

func TestOutputResult_Text(t *testing.T) {
	oldOutput := flagOutput
	flagOutput = ""
	defer func() { flagOutput = oldOutput }()

	textFnCalled := false
	captureStdout(t, func() {
		outputResult(nil, func() {
			textFnCalled = true
		})
	})

	if !textFnCalled {
		t.Error("textFn should be called when flagOutput is not \"json\"")
	}
}

func TestPrintFinal(t *testing.T) {
	output := captureStdout(t, func() {
		printFinal("transcript line")
	})

	expected := "transcript line\n"
	if output != expected {
		t.Errorf("expected %q, got %q", expected, output)
	}
}

func TestPrintPartial(t *testing.T) {
	// When stdout is a pipe (not a terminal), printPartial should write the
	// text without a carriage return prefix.
	output := captureStdout(t, func() {
		printPartial("partial transcript")
	})

	expected := "partial transcript"
	if output != expected {
		t.Errorf("expected %q, got %q", expected, output)
	}
}

func TestPrintPartial_MultipleUpdates(t *testing.T) {
	// Verify that multiple printPartial calls accumulate text (when not a
	// terminal, each call appends without \r).
	output := captureStdout(t, func() {
		printPartial("first ")
		printPartial("second ")
		printPartial("third")
	})

	expected := "first second third"
	if output != expected {
		t.Errorf("expected %q, got %q", expected, output)
	}
}

func TestPrintStatus_QuietSuppresses(t *testing.T) {
	oldQuiet := flagQuiet
	flagQuiet = true
	defer func() { flagQuiet = oldQuiet }()

	output := captureStderr(t, func() {
		printStatus("should not appear %s", "anywhere")
	})

	if output != "" {
		t.Errorf("expected no output when flagQuiet is true, got: %q", output)
	}
}

func TestPrintStatus_NonTerminal(t *testing.T) {
	// When stdout is a pipe (not a terminal), printStatus should not print.
	oldQuiet := flagQuiet
	flagQuiet = false
	defer func() { flagQuiet = oldQuiet }()

	output := captureStderr(t, func() {
		printStatus("status message %d", 42)
	})

	// In test context stdout is a pipe, so isTerminal() returns false.
	// printStatus should suppress output.
	if output != "" {
		t.Errorf("expected no output when not a terminal, got: %q", output)
	}
}

func TestIsTerminal(t *testing.T) {
	// When running in tests, stdout is a pipe, so isTerminal should return false.
	if isTerminal() {
		t.Error("expected isTerminal() to return false when stdout is a pipe")
	}
}
