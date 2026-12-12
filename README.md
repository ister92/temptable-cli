# temptable-cli

Print a Celsius to Fahrenheit conversion table with a configurable start, end, and step. Values can also be streamed from standard input.

## Quick start

Install from the module path:

```sh
go install github.com/ister92/temptable-cli@latest
```

Run a table from 0 to 100 in steps of 20:

```sh
temptable --from 0 --to 100 --step 20
```

```text
Celsius Fahrenheit
0.0     32.0
20.0    68.0
40.0    104.0
60.0    140.0
80.0    176.0
100.0   212.0
```

Run directly from a checkout:

```sh
go run . --from -40 --to 40 --step 20
```

## Options

| Flag | Default | Description |
| --- | --- | --- |
| --from | 0 | Start Celsius value |
| --to | 100 | End Celsius value, inclusive |
| --step | 10 | Step between Celsius values |
| --stdin | false | Read one Celsius value per line |
| --decimals | 1 | Digits after the decimal point |

## Standard input

```sh
printf '0\n25\n100\n' | temptable --stdin
```

```text
0.0 C = 32.0 F
25.0 C = 77.0 F
100.0 C = 212.0 F
```

Blank lines and lines starting with # are skipped.

## Examples

Negative ranges work with the same flags:

```sh
temptable --from -40 --to 40 --step 20
```

```text
Celsius Fahrenheit
-40.0   -40.0
-20.0   -4.0
0.0     32.0
20.0    68.0
40.0    104.0
```

## How it works

The table builder computes the row count first, then uses an index loop so floating-point steps do not drift. Input mode uses bufio.Scanner and accepts one numeric value per line.

## Development and limits

```sh
go test ./...
go vet ./...
gofmt -l .
```

The tool handles Celsius input only and prints one table or one stdin conversion list per run. It uses the Go standard library and is released under the MIT license; see LICENSE.
