package gleifcsv

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/YoumnaSalloum/leidiff/internal/domain"
)

//"2026-04-28T13:17:00Z","0292002717G4T0CH6E65","ACME LIMITED","","","","","NG","GENERAL","ACTIVE","ISSUED","RA000469","264978","","",""
func csvRow(values map[string]string) string {
	v := map[string]string{
		"LEI":                             "0292002717G4T0CH6E65",
		"Entity.LegalName":                "ACME LIMITED",
		"Entity.LegalJurisdiction":        "NG",
		"Entity.EntityCategory":           "GENERAL",
		"Entity.EntityStatus":             "ACTIVE",
		"Registration.RegistrationStatus": "ISSUED",
		"Entity.RegistrationAuthority.RegistrationAuthorityID":       "RA000469",
		"Entity.RegistrationAuthority.RegistrationAuthorityEntityID": "264978",
		"Registration.LastUpdateDate":                                "2026-04-28T13:17:00Z",
	}
	for k, val := range values {
		v[k] = val
	}
	var fields []string
	for _, col := range minimalHeader() {
		fields = append(fields, `"`+strings.ReplaceAll(v[col], `"`, `""`)+`"`)
	}
	return strings.Join(fields, ",")
}

func csvFile(rows ...string) string {
	header := `"` + strings.Join(minimalHeader(), `","`) + `"`
	return strings.Join(append([]string{header}, rows...), "\r\n") + "\r\n"
}

func readAll(t *testing.T, file string) []domain.Row {
	t.Helper()
	r, err := NewReader(strings.NewReader(file))
	if err != nil {
		t.Fatal(err)
	}
	var rows []domain.Row
	for {
		row, err := r.Next()
		if errors.Is(err, io.EOF) {
			return rows
		}
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, row)
	}
}

func readOne(t *testing.T, values map[string]string) domain.Row {
	t.Helper()
	rows := readAll(t, csvFile(csvRow(values)))
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	return rows[0]
}

func TestValidRow(t *testing.T) {
	row := readOne(t, map[string]string{
		"Entity.OtherEntityNames.OtherEntityName.1":         "ACME TRADING",
		"Entity.OtherEntityNames.OtherEntityName.1.xmllang": "en",
		"Entity.OtherEntityNames.OtherEntityName.1.type":    "TRADING_OR_OPERATING_NAME",
		"Entity.SuccessorEntity.1.SuccessorLEI":             "2138003CABK6TVCA3L24",
	})
	want := &domain.Entity{
		LEI: "0292002717G4T0CH6E65", Name: "ACME LIMITED",
		OtherNames:   []domain.OtherName{{Name: "ACME TRADING", Type: "TRADING_OR_OPERATING_NAME", Lang: "en"}},
		Jurisdiction: "NG", Category: "GENERAL", EntityStatus: "ACTIVE", RegistrationStatus: "ISSUED",
		RegistrationAuthority: &domain.RegistrationAuthority{ID: "RA000469", EntityID: "264978"},
		Successors:            []string{"2138003CABK6TVCA3L24"},
		LastUpdate:            "2026-04-28",
	}
	if !reflect.DeepEqual(row.Entity, want) {
		t.Errorf("got  %+v\nwant %+v", row.Entity, want)
	}
	if row.Line != 2 {
		t.Errorf("line = %d, want 2 (line 1 is the header)", row.Line)
	}
}

func TestSuccessorGivenByNameOnly(t *testing.T) {
	// Real case: STOLT TANKERS B.V. points at "Stolt-Nielsen BV", which has no LEI.
	e := readOne(t, map[string]string{"Entity.SuccessorEntity.1.SuccessorEntityName": "Stolt-Nielsen BV"}).Entity
	if len(e.Successors) != 0 || !reflect.DeepEqual(e.SuccessorNames, []string{"Stolt-Nielsen BV"}) {
		t.Errorf("successors = %v, names = %v", e.Successors, e.SuccessorNames)
	}
}

func TestPlaceholdersBecomeNoValue(t *testing.T) {
	e := readOne(t, map[string]string{
		"Entity.EntityStatus": "NULL",
		"Entity.RegistrationAuthority.RegistrationAuthorityEntityID": "N/A",
		"Entity.LegalName": "  ACME LIMITED\u00a0",
	}).Entity
	if e.EntityStatus != "" || e.RegistrationAuthority.EntityID != "" || e.Name != "ACME LIMITED" {
		t.Errorf("got %+v", e)
	}
}

func TestBadDateDropsTheDateNotTheRow(t *testing.T) {
	row := readOne(t, map[string]string{"Registration.LastUpdateDate": "30/11/2026"})
	if row.Entity == nil {
		t.Fatalf("row was rejected: %+v", row.Reject)
	}
	if row.Entity.LastUpdate != "" {
		t.Errorf("bad date kept: %q", row.Entity.LastUpdate)
	}
	if len(row.FieldIssues) != 1 || row.FieldIssues[0].Reason != domain.ReasonInvalidDate {
		t.Errorf("field issues = %+v", row.FieldIssues)
	}
}

func TestCity(t *testing.T) {
	row := readOne(t, map[string]string{"Entity.LegalAddress.City": "Lagos"}).Entity
	if row.City != "Lagos" {
		t.Errorf("got city %q, want Lagos", row.City)
	}
}

	
	
func TestRejectedRows(t *testing.T) {
	tests := []struct {
		name   string
		values map[string]string
		want   domain.Reason
	}{
		{"bad check digits (real LEI from the sample)", map[string]string{"LEI": "39120001VMK3CA5KYR24"}, domain.ReasonLEIChecksum},
		{"too short", map[string]string{"LEI": "0292002717"}, domain.ReasonLEILength},
		{"lowercase", map[string]string{"LEI": "0292002717g4t0ch6e65"}, domain.ReasonLEICharset},
		{"no LEI", map[string]string{"LEI": ""}, domain.ReasonLEIMissing},
		{"no legal name", map[string]string{"Entity.LegalName": "  "}, domain.ReasonMissingName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row := readOne(t, tt.values)
			if row.Entity != nil || row.Reject == nil || row.Reject.Reason != tt.want || row.Reject.Line != 2 {
				t.Errorf("got entity=%+v reject=%+v, want reason %s on line 2", row.Entity, row.Reject, tt.want)
			}
		})
	}
}

func TestWrongFieldCount(t *testing.T) {
	rows := readAll(t, csvFile(`"0292002717G4T0CH6E65","ACME"`))
	if len(rows) != 1 || rows[0].Reject == nil || rows[0].Reject.Reason != domain.ReasonFieldCount {
		t.Errorf("got %+v", rows)
	}
}

func TestBrokenQuoteDoesNotStopReading(t *testing.T) {
	broken := `"2138003CABK6TVCA3L24","ACME "BROKEN" LTD"` + strings.Repeat(`,""`, len(minimalHeader())-2)
	rows := readAll(t, csvFile(csvRow(nil), broken, csvRow(map[string]string{"LEI": "2138003CABK6TVCA3L24"})))

	if rows[0].Entity == nil {
		t.Error("first row should be fine")
	}
	if rows[1].Reject == nil || rows[1].Reject.Reason != domain.ReasonCSVParse {
		t.Errorf("second row should be a parse error, got %+v", rows[1])
	}
	if last := rows[len(rows)-1]; last.Entity == nil {
		t.Error("the row after the broken one was not read")
	}
}

func TestEmptyFile(t *testing.T) {
	if _, err := NewReader(strings.NewReader("")); err == nil {
		t.Error("empty file accepted")
	}
}