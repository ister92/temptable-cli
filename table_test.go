package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestCelsiusToFahrenheit(t *testing.T) {
	cases := []struct {
		name string
		in   float64
		want float64
	}{
		{"freezing", 0, 32},
		{"boiling", 100, 212},
		{"negative forty", -40, -40},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := celsiusToFahrenheit(tc.in)
			if math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("celsiusToFahrenheit(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestBuildTable(t *testing.T) {
	rows, err := buildTable(0, 20, 10)
	if err != nil {
		t.Fatalf("buildTable returned error: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("len(rows) = %d, want 3", len(rows))
	}
	if rows[2].Celsius != 20 || rows[2].Fahrenheit != 68 {
		t.Fatalf("last row = %+v, want 20 C / 68 F", rows[2])
	}
}

func TestBuildTableRejectsBadInput(t *testing.T) {
	if _, err := buildTable(0, 10, 0); err == nil {
		t.Fatal("expected error for zero step")
	}
	if _, err := buildTable(10, 0, 5); err == nil {
		t.Fatal("expected error when to is less than from")
	}
}

func TestReadTemperatures(t *testing.T) {
	input := "0\n10\n# ignored\n\n20\n"
	values, err := readTemperatures(strings.NewReader(input))
	if err != nil {
		t.Fatalf("readTemperatures returned error: %v", err)
	}
	want := []float64{0, 10, 20}
	if len(values) != len(want) {
		t.Fatalf("len(values) = %d, want %d", len(values), len(want))
	}
	for i := range want {
		if values[i] != want[i] {
			t.Fatalf("values[%d] = %v, want %v", i, values[i], want[i])
		}
	}
}

func TestReadTemperaturesRejectsInvalidLine(t *testing.T) {
	if _, err := readTemperatures(strings.NewReader("0\nwarm\n")); err == nil {
		t.Fatal("expected error for non-numeric input")
	}
}

func TestRunPrintsTable(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--from", "0", "--to", "20", "--step", "10"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit code = %d, stderr = %q", code, stderr.String())
	}
	output := stdout.String()
	if !strings.Contains(output, "Celsius\tFahrenheit") {
		t.Fatalf("missing header in %q", output)
	}
	if !strings.Contains(output, "20.0\t68.0") {
		t.Fatalf("missing final row in %q", output)
	}
}

func TestRunReadsStdin(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--stdin"}, strings.NewReader("0\n100\n"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit code = %d, stderr = %q", code, stderr.String())
	}
	output := stdout.String()
	if !strings.Contains(output, "0.0 C = 32.0 F") || !strings.Contains(output, "100.0 C = 212.0 F") {
		t.Fatalf("unexpected output %q", output)
	}
}

func TestRunRejectsInvalidStep(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--step", "0"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("run exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "step must be greater than zero") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
