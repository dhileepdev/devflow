package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"example.com/devflow/internal/shipguard/reporting"
)

const maxInputSize = 16 * 1024 * 1024

func main() {
	os.Exit(run())
}

func run() int {
	input := flag.String(
		"input",
		"",
		"Normalized JSON report",
	)

	output := flag.String(
		"output",
		"shipguard.sarif",
		"Output report path",
	)

	format := flag.String(
		"format",
		"sarif",
		"Output format: json or sarif",
	)

	flag.Parse()

	if *input == "" {
		fmt.Fprintln(os.Stderr, "--input is required")
		return 2
	}

	if *format != "sarif" && *format != "json" {
		fmt.Fprintln(os.Stderr, "unsupported format")
		return 2
	}

	report, err := readReport(*input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	normalized, err := reporting.Normalize(report)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	err = writeAtomic(*output, func(writer io.Writer) error {
		switch *format {
		case "sarif":
			return reporting.WriteSARIF(writer, normalized)
		default:
			return reporting.WriteJSON(writer, normalized)
		}
	})

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	summary := normalized.Summary()

	fmt.Fprintf(
		os.Stderr,
		"ShipGuard: status=%s errors=%d warnings=%d notes=%d\n",
		normalized.Status,
		summary.Errors,
		summary.Warnings,
		summary.Notes,
	)

	return normalized.ExitCode()
}

func readReport(filename string) (reporting.Report, error) {
	file, err := os.Open(filename)
	if err != nil {
		return reporting.Report{}, err
	}

	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return reporting.Report{}, err
	}

	if !info.Mode().IsRegular() ||
		info.Size() > maxInputSize {

		return reporting.Report{}, fmt.Errorf(
			"invalid or oversized input file",
		)
	}

	reader := &io.LimitedReader{
		R: file,
		N: maxInputSize + 1,
	}

	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()

	var report reporting.Report

	if err := decoder.Decode(&report); err != nil {
		return reporting.Report{}, err
	}

	var trailing any

	if err := decoder.Decode(&trailing); err != io.EOF {
		return reporting.Report{}, fmt.Errorf(
			"unexpected trailing JSON content",
		)
	}

	if reader.N <= 0 {
		return reporting.Report{}, fmt.Errorf(
			"report exceeds input size limit",
		)
	}

	return report, nil
}

func writeAtomic(
	filename string,
	write func(io.Writer) error,
) error {
	dir := filepath.Dir(filename)

	file, err := os.CreateTemp(
		dir,
		".shipguard-report-*",
	)

	if err != nil {
		return err
	}

	tempName := file.Name()

	defer os.Remove(tempName)
	defer file.Close()

	if err := write(file); err != nil {
		return err
	}

	if err := file.Sync(); err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(tempName, filename)
}
