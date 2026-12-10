package gleifcsv

import (
	"fmt"
	"strings"
)

// Column names in the GLEIF CSV header.
const (
	colLEI                = "LEI"
	colLegalName          = "Entity.LegalName"
	colJurisdiction       = "Entity.LegalJurisdiction"
	colCity               = "Entity.LegalAddress.City"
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
	maxRepeatedColumns = 100
)

var requiredColumns = []string{
	colLEI, colLegalName, colJurisdiction, colCategory, colEntityStatus,
	colRegistrationStatus, colRAID, colRAEntityID, colLastUpdate,
}

type nameColumns struct{ name, lang, typ int }

type successorColumns struct{ lei, name int }

type columns struct {
	width                                        int // number of columns in the header
	lei, legalName, jurisdiction, category, city int
	entityStatus, registrationStatus, lastUpdate int
	raID, raEntityID                             int
	otherNames, translitNames                    []nameColumns
	successors                                   []successorColumns
}

// build the map from the header,[headerName,positionNumber].
func resolveColumns(header []string) (columns, error) {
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
	//for optional columns, to return column positions if exists or -1.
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
		city:               lookup(colCity),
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
