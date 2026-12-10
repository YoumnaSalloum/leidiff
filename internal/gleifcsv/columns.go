package gleifcsv

import (
	"fmt"
	"strings"
)

// Column names in the GLEIF CSV header. We find columns by name, not by
// position, so the code still works if GLEIF adds or moves a column.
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

	// Columns that repeat: %d is 1, 2, 3, ...
	fmtOtherName       = "Entity.OtherEntityNames.OtherEntityName.%d"
	fmtTranslitName    = "Entity.TransliteratedOtherEntityNames.TransliteratedOtherEntityName.%d"
	fmtSuccessorLEI    = "Entity.SuccessorEntity.%d.SuccessorLEI"
	fmtSuccessorName   = "Entity.SuccessorEntity.%d.SuccessorEntityName"
	suffixLang         = ".xmllang"
	suffixType         = ".type"
	maxRepeatedColumns = 100 // stop looking after this many
)

// requiredColumns must be in the header, or this is not a file we can read.
var requiredColumns = []string{
	colLEI, colLegalName, colJurisdiction, colCategory, colEntityStatus,
	colRegistrationStatus, colRAID, colRAEntityID, colLastUpdate,
}

// nameColumns is where one name, its language and its type are.
// -1 means the column is not in the file.
type nameColumns struct{ name, lang, typ int }

// successorColumns is where one successor's LEI and name are.
type successorColumns struct{ lei, name int }

// columns holds the position of every field we read.
type columns struct {
	width int // number of columns in the header

	lei, legalName, jurisdiction, category       int
	entityStatus, registrationStatus, lastUpdate int
	raID, raEntityID                             int
	otherNames, translitNames                    []nameColumns
	successors                                   []successorColumns
}

// resolveColumns finds the position of every column we need in the header.
func resolveColumns(header []string) (columns, error) {
	// Build the map from the header: column name -> position.
	index := make(map[string]int, len(header))
	for i, name := range header {
		name = strings.TrimSpace(name)
		if _, dup := index[name]; dup {
			return columns{}, fmt.Errorf("header has column %q twice", name)
		}
		index[name] = i
	}

	var missing []string
	for _, name := range requiredColumns {
		if _, ok := index[name]; !ok {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return columns{}, fmt.Errorf("header is missing required columns: %s", strings.Join(missing, ", "))
	}

	// lookup is for optional columns: it returns the position, or -1 if
	// the column is not in the file (0 would look like a real position).
	lookup := func(name string) int {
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
		otherNames:         discoverNames(fmtOtherName, lookup),
		translitNames:      discoverNames(fmtTranslitName, lookup),
		successors:         discoverSuccessors(lookup),
	}, nil
}

// discoverNames finds name groups 1, 2, 3, ... until one is missing.
// GLEIF has 5 today; this way we don't depend on that number.
func discoverNames(format string, lookup func(string) int) []nameColumns {
	var groups []nameColumns
	for n := 1; n <= maxRepeatedColumns; n++ {
		base := fmt.Sprintf(format, n)
		name := lookup(base)
		if name < 0 {
			break
		}
		groups = append(groups, nameColumns{
			name: name,
			lang: lookup(base + suffixLang),
			typ:  lookup(base + suffixType),
		})
	}
	return groups
}

func discoverSuccessors(lookup func(string) int) []successorColumns {
	var groups []successorColumns
	for n := 1; n <= maxRepeatedColumns; n++ {
		l, name := lookup(fmt.Sprintf(fmtSuccessorLEI, n)), lookup(fmt.Sprintf(fmtSuccessorName, n))
		if l < 0 && name < 0 {
			break
		}
		groups = append(groups, successorColumns{lei: l, name: name})
	}
	return groups
}
