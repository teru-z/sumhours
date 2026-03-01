package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

func makeParseHoursLine(re *regexp.Regexp) func(string) (float64, bool) {
	return func(line string) (float64, bool) {
		m := re.FindStringSubmatch(line)
		if m == nil {
			return 0, false
		}

		v, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			return 0, false
		}

		return v, true
	}
}

var parseHoursLine = makeParseHoursLine(regexp.MustCompile(`(\d+(?:\.\d+)?)h\s*$`))

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: sumhours <file>")
		os.Exit(1)
	}

	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()

	var total float64
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if v, ok := parseHoursLine(scanner.Text()); ok {
			total += v
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("Total: %.2fh\n", total)
}
