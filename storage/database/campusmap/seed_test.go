package campusmap

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateSeedAcceptsConsistentData(t *testing.T) {
	seed := validSeedData()
	require.NoError(t, validateSeed(seed))
}

func TestValidateSeedRejectsUnknownReferences(t *testing.T) {
	seed := validSeedData()
	seed.Places[0].CampusID = 2
	require.EqualError(t, validateSeed(seed), "place 1 references unknown campus 2")
}

func TestValidateSeedRejectsDuplicateEntranceIDs(t *testing.T) {
	seed := validSeedData()
	seed.Places = append(seed.Places, Place{
		ID: 2, CampusID: 1, CategoryID: 1, Name: "Another Gate",
		Entrances: []Entrance{{ID: 10001, Name: "Duplicate Entrance"}},
	})
	require.EqualError(t, validateSeed(seed), "duplicate entrance id 10001")
}

func validSeedData() SeedData {
	return SeedData{
		Version:    1,
		Campuses:   []Campus{{ID: 1, Code: "xiushan", Name: "Xiushan"}},
		Categories: []Category{{ID: 1, Name: "Gate"}},
		Places: []Place{{
			ID: 1, CampusID: 1, CategoryID: 1, Name: "Southeast Gate",
			Entrances: []Entrance{{ID: 10001, Name: "Main Entrance"}},
		}},
	}
}
