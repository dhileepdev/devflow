package main

import (
	"bytes"
	"encoding/json"
	"example.com/devflow/internal/shipguard/engine"
	"flag"
	"fmt"
	"io"
	"os"
)

func run(args []string, out, errout io.Writer) int {
	fail := func(err error) int { fmt.Fprintln(errout, err); return 2 }
	if len(args) == 0 || args[0] != "check" {
		return fail(fmt.Errorf("usage: shipguard check --file PATH"))
	}
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(errout)
	path := fs.String("file", "", "input JSON file")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if *path == "" || fs.NArg() != 0 {
		return fail(fmt.Errorf("provide --file PATH"))
	}
	f, err := os.Open(*path)
	if err != nil {
		return fail(err)
	}
	defer f.Close()
	const max = 1 << 20
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return fail(err)
	}
	if len(data) > max {
		return fail(fmt.Errorf("input exceeds 1 MiB"))
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var resources []engine.Resource
	if err = dec.Decode(&resources); err != nil {
		return fail(err)
	}
	var extra any
	if err = dec.Decode(&extra); err != io.EOF {
		return fail(fmt.Errorf("unexpected trailing input"))
	}
	report, err := engine.Check(resources)
	if err != nil {
		return fail(err)
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	if err = enc.Encode(report); err != nil {
		return fail(err)
	}
	if len(report.Findings) > 0 {
		return 1
	}
	return 0
}
func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
