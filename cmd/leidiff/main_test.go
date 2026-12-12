package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testdata/old.csv and new.csv are ~110 real rows copied from the June and
// December samples. They include a rename, status changes of both kinds, a
// register renumbering, a new successor, a new LEI, a DUPLICATE record, and
// the LEI with bad check digits (1 reject in 111 rows: under the 1% limit).

var update = flag.Bool("update", false, "rewrite golden files")

type result struct {
	code           int
	stdout, stderr string
}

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

func TestDiffMatchesGolden(t *testing.T) {
	dir := t.TempDir()
	// A chunk of 7 forces the on-disk external sort with many runs.
	r := runCLI(t, "diff", "-chunk", "7",
		"-rejects-old", filepath.Join(dir, "old.rej"), "-rejects-new", filepath.Join(dir, "new.rej"),
		"testdata/old.csv", "testdata/new.csv")
	if r.code != exitOK {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}

	golden := filepath.Join("testdata", "diff.golden.jsonl")
	if *update {
		if err := os.WriteFile(golden, []byte(r.stdout), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if r.stdout != string(want) {
		t.Errorf("diff output differs from %s:\n%s", golden, r.stdout)
	}
}

func TestDiffOutputDoesNotDependOnChunkSize(t *testing.T) {
	dir := t.TempDir()
	args := func(chunk string) []string {
		return []string{"diff", "-chunk", chunk, "-rejects-old", filepath.Join(dir, "o"), "-rejects-new", filepath.Join(dir, "n"),
			"testdata/old.csv", "testdata/new.csv"}
	}
	inMemory, onDisk := runCLI(t, args("1000000")...), runCLI(t, args("1")...)
	if inMemory.code != 0 || inMemory.stdout != onDisk.stdout {
		t.Error("in-memory and on-disk sorting gave different diffs")
	}
}

func TestDiffSummaryAndChanges(t *testing.T) {
	dir := t.TempDir()
	r := runCLI(t, "diff", "-rejects-old", filepath.Join(dir, "o"), "-rejects-new", filepath.Join(dir, "n"),
		"testdata/old.csv", "testdata/new.csv")
	lines := jsonLines(t, r.stdout)
	if len(lines) == 0 {
		t.Fatalf("no output (exit %d): %s", r.code, r.stderr)
	}
	last := lines[len(lines)-1]
	if last["type"] != "summary" {
		t.Fatalf("last line is not the summary: %v", last)
	}

	byType := map[string][]string{}
	for _, l := range lines[:len(lines)-1] {
		byType[l["type"].(string)] = append(byType[l["type"].(string)], l["lei"].(string))
	}
	expect := map[string]string{
		"name_changed":                   "0292002717G4T0CH6E65", // FBNQUEST -> QUEST MERCHANT BANK
		"entity_status_changed":          "21380011P3F5ODYYJM58",
		"registration_status_changed":    "097900CAKA0000268374", // ISSUED -> LAPSED
		"registration_authority_changed": "2138003CABK6TVCA3L24", // HMRC register replaced
		"successor_added":                "213800Q6WL9QKQPG9D10",
		"added":                          "1595LAHHWJFD74WBKC36",
	}
	for typ, lei := range expect {
		if !contains(byType[typ], lei) {
			t.Errorf("%s: %s missing; got %v", typ, lei, byType[typ])
		}
	}
	for _, lei := range append(byType["removed"], byType["added"]...) {
		if lei == "39120001VMK3CA5KYR24" {
			t.Error("an LEI rejected on both dates must not show up as added or removed")
		}
	}

	// Every change counted in the summary must have its own line.
	changes := last["changes"].(map[string]any)
	total := 0
	for _, n := range changes {
		total += int(n.(float64))
	}
	if total != len(lines)-1 {
		t.Errorf("summary counts %d changes, output has %d lines", total, len(lines)-1)
	}
}

func TestDiffRefusesBrokenSnapshot(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.csv")
	writeFile(t, broken, headerAndRows(t, "39120001VMK3CA5KYR24", "0292004418C5P3Y6I290"))

	r := runCLI(t, "diff", "-rejects-old", filepath.Join(dir, "o"), "-rejects-new", filepath.Join(dir, "n"),
		"testdata/old.csv", broken)
	if r.code != exitError || r.stdout != "" {
		t.Errorf("exit %d, stdout %q: a broken NEW file must give no diff (it would show false removals)", r.code, r.stdout)
	}
}

func TestUsageErrors(t *testing.T) {
	tests := [][]string{
		{},
		{"merge"},
		{"load"},
		{"load", "a.csv", "b.csv"},
		{"load", "-nope", "a.csv"},
		{"diff", "only-one.csv"},
		{"diff", "-chunk", "0", "a.csv", "b.csv"},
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

// A company whose row is broken in NEW must be reported as rejected_in_new,
// not as removed: it still exists, we just could not read its row.
func TestDiffSaysRejectedNotRemoved(t *testing.T) {
	dir := t.TempDir()
	var out []string
	for _, l := range strings.Split(readFile(t, "testdata/new.csv"), "\n") {
		l = strings.TrimSuffix(l, "\r")
		switch {
		case l == "", strings.HasPrefix(l, `"39120001VMK3CA5KYR24"`):
			continue // drop the bad-checksum row, to stay under the 1% limit
		case strings.HasPrefix(l, `"0292002717G4T0CH6E65"`):
			l = `"0292002717G4T0CH6E65","BROKEN ROW"` // too few fields
		}
		out = append(out, l)
	}
	newCSV := filepath.Join(dir, "new.csv")
	writeFile(t, newCSV, strings.Join(out, "\r\n")+"\r\n")

	r := runCLI(t, "diff", "-rejects-old", filepath.Join(dir, "o"), "-rejects-new", filepath.Join(dir, "n"),
		"testdata/old.csv", newCSV)
	if r.code != exitOK {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	if !strings.Contains(r.stdout, `{"type":"rejected_in_new","lei":"0292002717G4T0CH6E65"`) {
		t.Error("broken row in NEW was not reported as rejected_in_new")
	}
	if strings.Contains(r.stdout, `{"type":"removed","lei":"0292002717G4T0CH6E65"`) {
		t.Error("a company with a broken row was reported as removed")
	}
}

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

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
