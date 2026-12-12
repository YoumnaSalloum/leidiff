# leidiff

A command-line tool to load and compare snapshots of GLEIF's LEI Golden Copy. Go standard library only, Go 1.22 or newer.

## Run

```sh
go build -o leidiff ./cmd/leidiff

./leidiff load data/lei-2026-06-01.csv > entities.jsonl
./leidiff diff data/lei-2026-06-01.csv data/lei-2026-12-01.csv > changes.jsonl

go test ./...
```

`load` writes one JSON line per entity to stdout, a summary to stderr, and every rejected row to `<file name>.rejects.jsonl`. `diff` writes one JSON line per change and a summary line at the end; its rejects go to `old.rejects.jsonl` and `new.rejects.jsonl`.

Exit codes: `0` ok, `1` no records loaded, more than 1% of rows rejected, or a file error, `2` wrong arguments.

## Data

- `data/` (not in git, see `.gitignore`): put the two sample files from the take-home here, `lei-2026-06-01.csv` and `lei-2026-12-01.csv` (about 26,000 rows each, cut from GLEIF's Golden Copy). The commands above read them.
- `cmd/leidiff/testdata/`: `old.csv` and `new.csv` are about 110 rows copied byte for byte from those two samples. They include renames, both kinds of status change, a register change, a new successor, a new LEI and the LEI with bad check digits. `diff.golden.jsonl` is the expected diff of the two. Removals, duplicates and rejected rows are covered by the unit tests in `internal/diff`. No test needs the large files.
- Both commands write JSON lines (`.jsonl`): one JSON object per line.

## How it works

- `internal/lei` checks the LEI: 20 characters, `0-9A-Z`, ISO 7064 MOD 97-10 check digits.
- `internal/gleifcsv` reads the CSV one row at a time and finds columns by header name.
- `internal/snapshot` rejects duplicate LEIs and counts every row (`rows = loaded + rejected`).
- `internal/diff` compares two LEI-sorted snapshots side by side.
- `internal/extsort` sorts a snapshot by LEI on disk, in chunks, because the full file does not fit in memory and is not guaranteed to be sorted.

**Memory.** `load` streams the file; the only thing it keeps is the set of LEIs seen (for duplicates). `diff` sorts each file on disk, then reads both in order, so it keeps one chunk (`-chunk`, default 200,000 records) in memory at a time. I tested both on files 130 times the sample (3.3 million rows each, unsorted), made with `tools/mkscale`: `diff` took about 80 s and at most 368 MB of memory, `load` 33 s and 200 MB. With `-chunk 800000`, `diff` reached 861 MB, so the default of 200,000 keeps a safe margin.

## Decisions

- **No value**: empty, spaces (including non-breaking spaces, which the data has), or `N/A`, `NA`, `NULL`, `-`, `UNKNOWN` in any case. All of these appear in the sample. Legal names are only trimmed, because a real name must never be dropped.
- **Rejected rows**: invalid LEI, no legal name, wrong number of fields, broken quotes, duplicate LEI (the first row is kept). Each goes to the rejects file with its line number and reason.
- **A bad date drops only the date**, logged as `field_dropped`. Rejecting the whole row would make `diff` report a company as removed when it was not.
- `39120001VMK3CA5KYR24` is in GLEIF's file but its check digits are wrong (it is ANNULLED; its successor is the corrected LEI). It is rejected, as the brief asks.
- `lastUpdate` is the date in UTC, because the data uses many time zones.
- **Successors**: GLEIF gives a successor by LEI, or by name only when the successor has no LEI. Names go in `successorNames`. Without them, 7 of the 25 records that newly point at a successor in the sample would be missed.
- **Entity status and registration status are reported separately**: entity status is about the company (active or closed), registration status is about the LEI (issued, lapsed, retired...). A lapsed LEI can belong to a company that still exists.
- `rejected_in_old` / `rejected_in_new`: the LEI is in both files but its row could not be used in one (wrong number of fields, no legal name). Reporting it as added or removed would be wrong. Limit: a row with broken quotes has no readable LEI, and an LEI with a typo is a different LEI, so `diff` can only report those as removed; the rejects file still lists them with their line numbers.
- `diff` stops if either file fails the 1% rule: a broken file would produce thousands of false "removed" lines.

## Not done / next

- Address and parent-company changes.
- Reading the `.zip` from GLEIF directly.
- GLEIF's delta files, instead of comparing two full copies.
- A smaller temporary file format, to use less disk during `diff`.
- Delete the temporary files when `diff` is interrupted (Ctrl+C); today they stay in the system temp folder.
