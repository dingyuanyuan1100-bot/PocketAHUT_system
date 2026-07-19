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
	seed.Places[0].CategoryID = 2
	require.EqualError(t, validateSeed(seed), "place 1 references unknown category 2")
}

func TestValidateSeedRejectsInvalidCampusID(t *testing.T) {
	seed := validSeedData()
	seed.Places[0].CampusID = 3
	require.EqualError(t, validateSeed(seed), "place 1 references invalid campus id 3")
}

func validSeedData() SeedData {
	return SeedData{
		Version:    1,
		Categories: []Category{{ID: 1, Name: "Gate"}},
		Places: []Place{{
			ID: 1, CampusID: 1, CategoryID: 1, Name: "Southeast Gate",
		}},
	}
}
