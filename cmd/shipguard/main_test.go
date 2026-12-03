package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		body string
		code int
	}{{`[{"name":"api"}]`, 0}, {`[{"name":"api","requestMiB":20,"limitMiB":10}]`, 1}, {`[{"name":"api","unknown":1}]`, 2}, {`[] {}`, 2}, {`{`, 2}} {
		p := filepath.Join(t.TempDir(), "input.json")
		if e := os.WriteFile(p, []byte(tc.body), 0600); e != nil {
			t.Fatal(e)
		}
		var out, errs bytes.Buffer
		if got := run([]string{"check", "--file", p}, &out, &errs); got != tc.code {
			t.Fatalf("got %d want %d: %s", got, tc.code, errs.String())
		}
	}
}
