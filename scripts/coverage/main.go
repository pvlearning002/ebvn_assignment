package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 6 {
		fmt.Fprintln(os.Stderr, "usage: coverage <threshold> <input> <output> <html> <exclude-regex>")
		os.Exit(2)
	}

	threshold, err := strconv.ParseFloat(os.Args[1], 64)
	fatalIf(err)
	exclude, err := regexp.Compile(os.Args[5])
	fatalIf(err)

	input, err := os.Open(os.Args[2])
	fatalIf(err)
	defer input.Close()

	output, err := os.Create(os.Args[3])
	fatalIf(err)

	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		line := scanner.Text()
		if exclude.MatchString(line) {
			continue
		}
		if _, err := fmt.Fprintln(output, line); err != nil {
			output.Close()
			fatalIf(err)
		}
	}
	fatalIf(scanner.Err())
	fatalIf(output.Close())
	coverageOutput, err := exec.Command("go", "tool", "cover", "-func", os.Args[3]).CombinedOutput()
	fatalIf(err)
	var coverage float64
	foundTotal := false
	for _, line := range strings.Split(string(coverageOutput), "\n") {
		if strings.Contains(line, "total:") {
			fields := strings.Fields(line)
			value := strings.TrimSuffix(fields[len(fields)-1], "%")
			coverage, err = strconv.ParseFloat(value, 64)
			fatalIf(err)
			foundTotal = true
			break
		}
	}
	if !foundTotal {
		fatalIf(fmt.Errorf("go tool cover did not report a total"))
	}

	cmd := exec.Command("go", "tool", "cover", "-html="+os.Args[3], "-o", os.Args[4])
	if result, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprint(os.Stderr, string(result))
		fatalIf(err)
	}

	fmt.Printf("Total coverage: %.1f%%\n", coverage)
	if coverage < threshold {
		fmt.Fprintf(os.Stderr, "ERROR: Coverage (%.1f%%) is below threshold (%.1f%%)\n", coverage, threshold)
		os.Exit(1)
	}
	fmt.Printf("SUCCESS: Coverage (%.1f%%) meets threshold (%.1f%%)\n", coverage, threshold)
}

func fatalIf(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
