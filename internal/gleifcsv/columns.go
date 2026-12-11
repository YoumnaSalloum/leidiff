package gleifcsv

import (
	"fmt"
	"strings"
)

// We find columns by name, not by position, so the code still works if
// GLEIF adds or moves a column.
const (
	colLEI                = "LEI"
	colLegalName          = "Entity.LegalName"
	colJurisdiction       = "Entity.LegalJurisdiction"
	colCategory           = "Entity.EntityCategory"
	colEntityStatus       = "Entity.EntityStatus"
	colRegistrationStatus = "Registration.RegistrationStatus"
	colRAID               = "Entity.RegistrationAuthority.RegistrationAuthorityID"
	colRAEntityID         = "Entity.RegistrationAuthority.RegistrationAuthorityEntityID"
	colLastUpdate         = "Registration.LastUpdateDate"

	fmtOtherName     = "Entity.OtherEntityNames.OtherEntityName.%d"
	fmtTranslitName  = "Entity.TransliteratedOtherEntityNames.TransliteratedOtherEntityName.%d"
	fmtSuccessorLEI  = "Entity.SuccessorEntity.%d.SuccessorLEI"
	fmtSuccessorName = "Entity.SuccessorEntity.%d.SuccessorEntityName"
)

var required = []string{
	colLEI, colLegalName, colJurisdiction, colCategory, colEntityStatus,
	colRegistrationStatus, colRAID, colRAEntityID, colLastUpdate,
}

// -1 means the column is not in the file.
type nameColumns struct{ name, lang, typ int }

type successorColumns struct{ lei, name int }

type columns struct {
	width int

	lei, legalName, jurisdiction, category       int
	entityStatus, registrationStatus, lastUpdate int
	raID, raEntityID                             int
	otherNames, translitNames                    []nameColumns
	successors                                   []successorColumns
}

func findColumns(header []string) (columns, error) {
	index := make(map[string]int, len(header))
	for i, name := range header {
		name = strings.TrimSpace(name)
		if _, dup := index[name]; dup {
			return columns{}, fmt.Errorf("header has column %q twice", name)
		}
		index[name] = i
	}

	var missing []string
	for _, name := range required {
		if _, ok := index[name]; !ok {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return columns{}, fmt.Errorf("header is missing required columns: %s", strings.Join(missing, ", "))
	}

	// A map gives 0 for a missing key, and 0 is a real position (the LEI
	// column), so optional columns use -1 for "not in the file".
	pos := func(name string) int {
		if i, ok := index[name]; ok {
			return i
		}
		return -1
	}

	return columns{
		width:              len(header),
		lei:                index[colLEI],
		legalName:          index[colLegalName],
		jurisdiction:       index[colJurisdiction],
		category:           index[colCategory],
		entityStatus:       index[colEntityStatus],
		registrationStatus: index[colRegistrationStatus],
		lastUpdate:         index[colLastUpdate],
		raID:               index[colRAID],
		raEntityID:         index[colRAEntityID],
		otherNames:         findNames(fmtOtherName, pos),
		translitNames:      findNames(fmtTranslitName, pos),
		successors:         findSuccessors(pos),
	}, nil
}

// findNames finds groups 1, 2, 3... until one is missing, so we don't
// depend on GLEIF keeping exactly 5 of them.
func findNames(format string, pos func(string) int) []nameColumns {
	var groups []nameColumns
	for n := 1; ; n++ {
		base := fmt.Sprintf(format, n)
		name := pos(base)
		if name < 0 {
			return groups
		}
		groups = append(groups, nameColumns{name: name, lang: pos(base + ".xmllang"), typ: pos(base + ".type")})
	}
}

func findSuccessors(pos func(string) int) []successorColumns {
	var groups []successorColumns
	for n := 1; ; n++ {
		l, name := pos(fmt.Sprintf(fmtSuccessorLEI, n)), pos(fmt.Sprintf(fmtSuccessorName, n))
		if l < 0 && name < 0 {
			return groups
		}
		groups = append(groups, successorColumns{lei: l, name: name})
	}
}
