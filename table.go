package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

const maxRows = 10000

type tableRow struct {
	Celsius    float64
	Fahrenheit float64
}

func celsiusToFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

func buildTable(from, to, step float64) ([]tableRow, error) {
	if step <= 0 {
		return nil, errors.New("step must be greater than zero")
	}
	if to < from {
		return nil, errors.New("to must be greater than or equal to from")
	}
	span := (to - from) / step
	count := int(math.Floor(span+1e-9)) + 1
	if count > maxRows {
		return nil, fmt.Errorf("range produces %d rows; limit is %d", count, maxRows)
	}
	rows := make([]tableRow, 0, count)
	for i := 0; i < count; i++ {
		c := from + float64(i)*step
		rows = append(rows, tableRow{Celsius: c, Fahrenheit: celsiusToFahrenheit(c)})
	}
	return rows, nil
}

func readTemperatures(r io.Reader) ([]float64, error) {
	scanner := bufio.NewScanner(r)
	values := make([]float64, 0)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		value, err := strconv.ParseFloat(line, 64)
		if err != nil {
			return nil, fmt.Errorf("parse %q: %w", line, err)
		}
		values = append(values, value)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return values, nil
}

func tableHeader() string {
	return "Celsius\tFahrenheit"
}

func formatRow(row tableRow, decimals int) string {
	return fmt.Sprintf("%.*f\t%.*f", decimals, row.Celsius, decimals, row.Fahrenheit)
}

func formatConversion(celsius float64, decimals int) string {
	return fmt.Sprintf("%.*f C = %.*f F", decimals, celsius, decimals, celsiusToFahrenheit(celsius))
}
