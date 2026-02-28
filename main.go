package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

var reHours = regexp.MustCompile(`(\d+(?:\.\d+)?)h\s*$`)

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
		if m := reHours.FindStringSubmatch(scanner.Text()); m != nil {
			v, _ := strconv.ParseFloat(m[1], 64)
			total += v
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("Total: %.2fh\n", total)
}
