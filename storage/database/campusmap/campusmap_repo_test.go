package campusmap

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPlaceScopeKeywordUsesCaseInsensitivePartialMatching(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=unused"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)
	repo := NewRepo(db)

	query := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		var places []Place
		return tx.Table("map_places").
			Scopes(repo.placeScope(PlaceFilter{Keyword: " Eng "})).
			Find(&places)
	})

	require.Contains(t, query, "map_places.name ILIKE '%Eng%'")
	require.Contains(t, query, "place_alias.value ILIKE '%Eng%'")
	require.Contains(t, query, "map_places.description ILIKE '%Eng%'")
}
