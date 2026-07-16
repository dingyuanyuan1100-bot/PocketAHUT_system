package campusmap

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const campusMapSeedVersion = 1

type SeedData struct {
	Version    int        `json:"version"`
	Campuses   []Campus   `json:"campuses"`
	Categories []Category `json:"categories"`
	Places     []Place    `json:"places"`
}

type SeedResult struct {
	Campuses   int
	Categories int
	Places     int
	Entrances  int
}

func ImportSeed(ctx context.Context, db *gorm.DB, data SeedData) (SeedResult, error) {
	if err := validateSeed(data); err != nil {
		return SeedResult{}, err
	}

	result := SeedResult{
		Campuses:   len(data.Campuses),
		Categories: len(data.Categories),
		Places:     len(data.Places),
	}

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range data.Campuses {
			row := data.Campuses[i]
			row.Status = StatusPublished
			if err := upsertSeedRow(tx, &row, campusSeedColumns); err != nil {
				return fmt.Errorf("upsert campus %d: %w", row.ID, err)
			}
		}

		for i := range data.Categories {
			row := data.Categories[i]
			row.Status = StatusPublished
			if err := upsertSeedRow(tx, &row, categorySeedColumns); err != nil {
				return fmt.Errorf("upsert category %d: %w", row.ID, err)
			}
		}

		for i := range data.Places {
			row := data.Places[i]
			entrances := row.Entrances
			row.Entrances = nil
			row.Images = nil
			row.Campus = Campus{}
			row.Category = Category{}
			row.Status = StatusPublished
			if err := upsertSeedRow(tx, &row, placeSeedColumns); err != nil {
				return fmt.Errorf("upsert place %d: %w", row.ID, err)
			}

			for j := range entrances {
				entrance := entrances[j]
				entrance.PlaceID = row.ID
				if err := upsertSeedRow(tx, &entrance, entranceSeedColumns); err != nil {
					return fmt.Errorf("upsert entrance %d: %w", entrance.ID, err)
				}
				result.Entrances++
			}
		}

		return syncSeedSequences(tx)
	})
	if err != nil {
		return SeedResult{}, err
	}
	return result, nil
}

func validateSeed(data SeedData) error {
	if data.Version != campusMapSeedVersion {
		return fmt.Errorf("unsupported campus map seed version %d", data.Version)
	}
	if len(data.Campuses) == 0 || len(data.Categories) == 0 || len(data.Places) == 0 {
		return fmt.Errorf("campuses, categories, and places must not be empty")
	}

	campuses := make(map[int]struct{}, len(data.Campuses))
	for _, row := range data.Campuses {
		if row.ID <= 0 || row.Code == "" || row.Name == "" {
			return fmt.Errorf("campus seed contains an invalid row")
		}
		if _, exists := campuses[row.ID]; exists {
			return fmt.Errorf("duplicate campus id %d", row.ID)
		}
		campuses[row.ID] = struct{}{}
	}

	categories := make(map[int]struct{}, len(data.Categories))
	for _, row := range data.Categories {
		if row.ID <= 0 || row.Name == "" {
			return fmt.Errorf("category seed contains an invalid row")
		}
		if _, exists := categories[row.ID]; exists {
			return fmt.Errorf("duplicate category id %d", row.ID)
		}
		categories[row.ID] = struct{}{}
	}

	places := make(map[int]struct{}, len(data.Places))
	entrances := make(map[int]struct{})
	for _, row := range data.Places {
		if row.ID <= 0 || row.Name == "" {
			return fmt.Errorf("place seed contains an invalid row")
		}
		if _, exists := campuses[row.CampusID]; !exists {
			return fmt.Errorf("place %d references unknown campus %d", row.ID, row.CampusID)
		}
		if _, exists := categories[row.CategoryID]; !exists {
			return fmt.Errorf("place %d references unknown category %d", row.ID, row.CategoryID)
		}
		if _, exists := places[row.ID]; exists {
			return fmt.Errorf("duplicate place id %d", row.ID)
		}
		places[row.ID] = struct{}{}
		for _, entrance := range row.Entrances {
			if entrance.ID <= 0 || entrance.Name == "" {
				return fmt.Errorf("place %d contains an invalid entrance", row.ID)
			}
			if _, exists := entrances[entrance.ID]; exists {
				return fmt.Errorf("duplicate entrance id %d", entrance.ID)
			}
			entrances[entrance.ID] = struct{}{}
		}
	}
	return nil
}

func upsertSeedRow(tx *gorm.DB, row any, columns []string) error {
	return tx.Omit(clause.Associations).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns(columns),
	}).Create(row).Error
}

func syncSeedSequences(tx *gorm.DB) error {
	if tx.Dialector.Name() != "postgres" {
		return nil
	}
	for _, table := range []string{"map_campuses", "map_categories", "map_places", "map_place_entrances"} {
		statement := fmt.Sprintf(
			"SELECT setval(pg_get_serial_sequence('%s', 'id'), GREATEST(COALESCE((SELECT MAX(id) FROM %s), 0) + 1, 1), false)",
			table,
			table,
		)
		if err := tx.Exec(statement).Error; err != nil {
			return fmt.Errorf("sync sequence for %s: %w", table, err)
		}
	}
	return nil
}

var campusSeedColumns = []string{
	"code", "name", "center_latitude", "center_longitude", "boundary", "overlay_url",
	"overlay_bounds", "overlay_opacity", "sort_order", "status", "updated_at", "deleted_at",
}

var categorySeedColumns = []string{
	"name", "icon", "color", "sort_order", "status", "updated_at", "deleted_at",
}

var placeSeedColumns = []string{
	"campus_id", "category_id", "name", "aliases", "description", "latitude", "longitude",
	"view_count", "sort_order", "status", "updated_at", "deleted_at",
}

var entranceSeedColumns = []string{
	"place_id", "name", "latitude", "longitude", "is_primary", "graph_node_id", "sort_order", "updated_at",
}
