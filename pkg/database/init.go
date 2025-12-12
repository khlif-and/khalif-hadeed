package database

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	"gorm.io/gorm"
	_ "github.com/jackc/pgx/v5/stdlib"

)

func EnsureDBExists(dsn string) {
	dbName := extractDBName(dsn)
	// Mengubah koneksi ke database default 'postgres' untuk mengecek/membuat DB baru
	rootDSN := strings.Replace(dsn, "dbname="+dbName, "dbname=postgres", 1)

	db, err := sql.Open("pgx", rootDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var exists int
	checkQuery := fmt.Sprintf("SELECT 1 FROM pg_database WHERE datname = '%s'", dbName)
	err = db.QueryRow(checkQuery).Scan(&exists)

	if err == sql.ErrNoRows {
		// Buat database baru jika belum ada
		_, err = db.Exec(fmt.Sprintf("CREATE DATABASE \"%s\"", dbName))
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("Database '%s' created successfully", dbName)
	}
}

func ResetSchema(db *gorm.DB) {
	queries := []string{
		"DROP SCHEMA public CASCADE;",
		"CREATE SCHEMA public;",
		"GRANT ALL ON SCHEMA public TO public;",
	}

	for _, q := range queries {
		if err := db.Exec(q).Error; err != nil {
			log.Fatal(err)
		}
	}
}

func extractDBName(dsn string) string {
	parts := strings.Split(dsn, " ")
	for _, part := range parts {
		if strings.HasPrefix(part, "dbname=") {
			return strings.TrimPrefix(part, "dbname=")
		}
	}
	// Default DB Name diganti khusus untuk khalif-hadeed
	return "khalif_hadeed_db"
}