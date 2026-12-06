package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("temptable", flag.ContinueOnError)
	fs.SetOutput(stderr)
	from := fs.Float64("from", 0, "start Celsius value")
	to := fs.Float64("to", 100, "end Celsius value (inclusive)")
	step := fs.Float64("step", 10, "step between Celsius values")
	decimals := fs.Int("decimals", 1, "digits after the decimal point")
	useStdin := fs.Bool("stdin", false, "read Celsius values from standard input")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *step <= 0 {
		fmt.Fprintln(stderr, "step must be greater than zero")
		return 2
	}
	if *decimals < 0 || *decimals > 6 {
		fmt.Fprintln(stderr, "decimals must be between 0 and 6")
		return 2
	}
	if *useStdin {
		values, err := readTemperatures(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "read input: %v\n", err)
			return 1
		}
		for _, value := range values {
			fmt.Fprintln(stdout, formatConversion(value, *decimals))
		}
		return 0
	}
	rows, err := buildTable(*from, *to, *step)
	if err != nil {
		fmt.Fprintf(stderr, "build table: %v\n", err)
		return 2
	}
	fmt.Fprintln(stdout, tableHeader())
	for _, row := range rows {
		fmt.Fprintln(stdout, formatRow(row, *decimals))
	}
	return 0
}
