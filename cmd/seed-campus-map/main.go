package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/domye/campus/config"
	"github.com/domye/campus/storage/database"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
)

func main() {
	seedPath := flag.String("file", "data/campus-map/all-campuses.json", "path to the campus map seed JSON file")
	flag.Parse()

	if err := config.Init(); err != nil {
		log.Fatalf("load config: %v", err)
	}
	cfg := config.GetConfig()
	db, err := database.InitDB(
		cfg.Database.DSN,
		cfg.Database.MaxIdleConns,
		cfg.Database.MaxOpenConns,
		cfg.Database.MaxLifetime,
		cfg.App.Debug,
	)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("get database handle: %v", err)
	}
	defer sqlDB.Close()

	file, err := os.Open(*seedPath)
	if err != nil {
		log.Fatalf("open seed file: %v", err)
	}
	defer file.Close()

	var seed campusmapDB.SeedData
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&seed); err != nil {
		log.Fatalf("decode seed file: %v", err)
	}

	result, err := campusmapDB.ImportSeed(context.Background(), db, seed)
	if err != nil {
		log.Fatalf("import campus map seed: %v", err)
	}
	fmt.Printf(
		"Campus map seed imported: %d campus, %d categories, %d places, %d entrances\n",
		result.Campuses,
		result.Categories,
		result.Places,
		result.Entrances,
	)
}
