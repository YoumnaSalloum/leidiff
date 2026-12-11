// Command mkscale builds a large synthetic snapshot from a small one, to test
// leidiff at Golden Copy scale (millions of rows) without the real files.
//
//	go run ./tools/mkscale -copies 130 lei-2026-06-01.csv > big-06.csv
//
// Copy 0 keeps the original LEIs. Copy k replaces the first three characters
// with k in base 36 and recomputes the check digits, so every LEI is valid
// and unique, and the output is no longer sorted by LEI. Running it with the
// same -copies on two snapshots keeps LEIs matched between them.
package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"
)

func main() {
	copies := flag.Int("copies", 130, "number of copies of each row")
	flag.Parse()
	if flag.NArg() != 1 || *copies < 1 || *copies > 36*36*36 {
		log.Fatal("usage: mkscale -copies N SNAPSHOT.csv > OUT.csv (1 <= N <= 46656)")
	}
	if err := run(flag.Arg(0), *copies, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(path string, copies int, out io.Writer) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	r := csv.NewReader(bufio.NewReaderSize(f, 1<<20))
	bw := bufio.NewWriterSize(out, 1<<20)
	w := csv.NewWriter(bw)
	w.UseCRLF = true

	header, err := r.Read()
	if err != nil {
		return err
	}
	if err := w.Write(header); err != nil {
		return err
	}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		orig := rec[0]
		for k := 0; k < copies; k++ {
			if k > 0 && len(orig) == 20 {
				prefix := strings.ToUpper(strconv.FormatInt(int64(k), 36))
				prefix = strings.Repeat("0", 3-len(prefix)) + prefix
				rec[0] = withCheckDigits(prefix + orig[3:18])
			}
			if err := w.Write(rec); err != nil {
				return err
			}
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return err
	}
	return bw.Flush()
}

// withCheckDigits appends ISO 7064 MOD 97-10 check digits to an 18-char base.
func withCheckDigits(base string) string {
	var digits strings.Builder
	for _, c := range base + "00" {
		n, _ := strconv.ParseInt(string(c), 36, 64)
		digits.WriteString(strconv.FormatInt(n, 10))
	}
	num, _ := new(big.Int).SetString(digits.String(), 10)
	check := 98 - new(big.Int).Mod(num, big.NewInt(97)).Int64()
	return fmt.Sprintf("%s%02d", base, check)
}
