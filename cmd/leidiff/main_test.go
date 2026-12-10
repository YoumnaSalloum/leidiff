package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testdata/old.csv has 111 real rows copied from the June sample, including
// the LEI with bad check digits (1 reject in 111 rows: under the 1% limit).

type result struct {
	code           int
	stdout, stderr string
}

// runCLI runs the command as if typed in a terminal, and captures its output.
func runCLI(t *testing.T, args ...string) result {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return result{code, out.String(), errOut.String()}
}

func TestLoad(t *testing.T) {
	rejects := filepath.Join(t.TempDir(), "rejects.jsonl")
	r := runCLI(t, "load", "-rejects", rejects, "testdata/old.csv")
	if r.code != exitOK {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}

	entities := jsonLines(t, r.stdout)
	if len(entities) != 110 {
		t.Errorf("loaded %d entities, want 110 (111 rows, 1 bad checksum)", len(entities))
	}
	for _, e := range entities {
		for k, v := range e {
			if v == "" || v == nil {
				t.Errorf("%v: field %q has no value but was not left out", e["lei"], k)
			}
		}
	}

	rej := readFile(t, rejects)
	if !strings.Contains(rej, `"lei":"39120001VMK3CA5KYR24"`) || !strings.Contains(rej, "lei_invalid_checksum") {
		t.Errorf("rejects file does not trace the bad row:\n%s", rej)
	}
	if !strings.Contains(r.stderr, `"rejected":1`) {
		t.Errorf("stderr summary missing reject count: %s", r.stderr)
	}
}

func TestLoadFailsWhenTooManyRowsRejected(t *testing.T) {
	dir := t.TempDir()
	// Header + the bad-checksum row + one good row: 50% rejected.
	csv := filepath.Join(dir, "bad.csv")
	writeFile(t, csv, headerAndRows(t, "39120001VMK3CA5KYR24", "0292004418C5P3Y6I290"))
	rejects := filepath.Join(dir, "rej.jsonl")

	r := runCLI(t, "load", "-rejects", rejects, csv)
	if r.code != exitError || !strings.Contains(r.stderr, "more than 1%") {
		t.Errorf("exit %d, stderr %q; want exit 1 with a reason", r.code, r.stderr)
	}
	// Failing does not hide anything: the good row is still written and
	// the bad one is still in the rejects file.
	if len(jsonLines(t, r.stdout)) != 1 || !strings.Contains(readFile(t, rejects), "39120001VMK3CA5KYR24") {
		t.Error("output or rejects lost when the check failed")
	}
}

func TestLoadFailsOnEmptySnapshot(t *testing.T) {
	csv := filepath.Join(t.TempDir(), "empty.csv")
	writeFile(t, csv, headerAndRows(t)) // header only
	r := runCLI(t, "load", "-rejects", csv+".rej", csv)
	if r.code != exitError || !strings.Contains(r.stderr, "no records") {
		t.Errorf("exit %d, stderr %q", r.code, r.stderr)
	}
}

// A wrong command line must exit with code 2.
func TestUsageErrors(t *testing.T) {
	tests := [][]string{
		{},
		{"merge"},
		{"load"},
		{"load", "a.csv", "b.csv"},
		{"load", "-nope", "a.csv"},
	}
	for _, args := range tests {
		if r := runCLI(t, args...); r.code != exitUsage {
			t.Errorf("%v: exit %d, want %d", args, r.code, exitUsage)
		}
	}
}

func TestMissingFileIsAnErrorNotACrash(t *testing.T) {
	r := runCLI(t, "load", "-rejects", filepath.Join(t.TempDir(), "r"), "does-not-exist.csv")
	if r.code != exitError || !strings.Contains(r.stderr, "does-not-exist.csv") {
		t.Errorf("exit %d, stderr %q", r.code, r.stderr)
	}
}

// headerAndRows builds a small CSV: the header of testdata/old.csv plus the
// rows of the given LEIs, copied exactly.
func headerAndRows(t *testing.T, leis ...string) string {
	t.Helper()
	// Split on "\n" and drop the "\r", so the test works whether git
	// checked the file out with Windows (CRLF) or Unix (LF) line endings.
	var lines []string
	for _, l := range strings.Split(readFile(t, "testdata/old.csv"), "\n") {
		if l = strings.TrimSuffix(l, "\r"); l != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 || !strings.HasPrefix(lines[0], `"LEI"`) {
		t.Fatal("testdata/old.csv is empty or does not start with the GLEIF header")
	}

	out := []string{lines[0]}
	for _, lei := range leis {
		for _, l := range lines[1:] {
			if strings.HasPrefix(l, `"`+lei+`"`) {
				out = append(out, l)
			}
		}
	}
	return strings.Join(out, "\r\n") + "\r\n"
}

// jsonLines parses output with one JSON object per line.
func jsonLines(t *testing.T, s string) []map[string]any {
	t.Helper()
	var out []map[string]any
	sc := bufio.NewScanner(strings.NewReader(s))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("not a JSON line: %q: %v", sc.Text(), err)
		}
		out = append(out, m)
	}
	return out
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
