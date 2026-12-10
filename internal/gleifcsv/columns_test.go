package gleifcsv

import (
	"strings"
	"testing"
)

// minimalHeader has only the columns leidiff needs, in a different order
// from GLEIF's file, plus one we ignore.
func minimalHeader() []string {
	return []string{
		"Registration.LastUpdateDate", "LEI", "Entity.LegalName",
		"Entity.OtherEntityNames.OtherEntityName.1",
		"Entity.OtherEntityNames.OtherEntityName.1.xmllang",
		"Entity.OtherEntityNames.OtherEntityName.1.type",
		"Entity.OtherEntityNames.OtherEntityName.2",
		"Entity.LegalJurisdiction", "Entity.EntityCategory", "Entity.EntityStatus",
		"Registration.RegistrationStatus",
		"Entity.RegistrationAuthority.RegistrationAuthorityID",
		"Entity.RegistrationAuthority.RegistrationAuthorityEntityID",
		"Entity.SuccessorEntity.1.SuccessorLEI", "Entity.SuccessorEntity.1.SuccessorEntityName",
		"Some.Column.We.Ignore","Entity.LegalAddress.City",
	}
}

func TestColumnsAreFoundByNameNotPosition(t *testing.T) {
	cols, err := resolveColumns(minimalHeader())
	if err != nil {
		t.Fatal(err)
	}
	if cols.lei != 1 || cols.legalName != 2 || cols.lastUpdate != 0 {
		t.Errorf("lei=%d legalName=%d lastUpdate=%d, want 1, 2, 0", cols.lei, cols.legalName, cols.lastUpdate)
	}
	if cols.width != len(minimalHeader()) {
		t.Errorf("width = %d, want %d", cols.width, len(minimalHeader()))
	}
}

func TestRepeatedGroupsAreDiscovered(t *testing.T) {
	cols, err := resolveColumns(minimalHeader())
	if err != nil {
		t.Fatal(err)
	}
	// Two other-name groups: the first has lang and type, the second has
	// neither (index -1 means "column not in the file").
	want := []nameColumns{{name: 3, lang: 4, typ: 5}, {name: 6, lang: -1, typ: -1}}
	if len(cols.otherNames) != 2 || cols.otherNames[0] != want[0] || cols.otherNames[1] != want[1] {
		t.Errorf("otherNames = %+v, want %+v", cols.otherNames, want)
	}
	if len(cols.translitNames) != 0 {
		t.Errorf("translitNames = %+v, want none: those columns are absent", cols.translitNames)
	}
	if len(cols.successors) != 1 || cols.successors[0] != (successorColumns{lei: 13, name: 14}) {
		t.Errorf("successors = %+v", cols.successors)
	}
}

func TestMissingRequiredColumnIsAnError(t *testing.T) {
	header := minimalHeader()[:2] // only LastUpdateDate and LEI
	_, err := resolveColumns(header)
	if err == nil {
		t.Fatal("a header without Entity.LegalName was accepted")
	}
	// The message must name what is missing, so the user can fix the file.
	if !strings.Contains(err.Error(), "Entity.LegalName") {
		t.Errorf("error %q does not name the missing column", err)
	}
}

func TestDuplicateColumnIsAnError(t *testing.T) {
	// With "LEI" twice we cannot know which one to read.
	if _, err := resolveColumns(append(minimalHeader(), "LEI")); err == nil {
		t.Error("a header with LEI twice was accepted")
	}
}