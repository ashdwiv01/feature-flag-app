package main

import (
	"database/sql"
	"feature-flag-service/internal/cache"
	"feature-flag-service/internal/handler"
	"feature-flag-service/internal/repository"
	"feature-flag-service/internal/service"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "flags.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := createOrMigrateSchema(db); err != nil {
		log.Fatalf("Failed to create/migrate schema: %v", err)
	}

	repo := repository.NewFlagRepository(db)
	flagCache := cache.NewFlagCache(10*time.Second, 2*time.Minute)
	flagService := service.NewFlagService(repo, flagCache)
	h := handler.NewFlagHandler(flagService)

	http.HandleFunc("/flags", withCORS(h.HandleLegacyFlags))

	http.HandleFunc("/apps/", withCORS(h.HandleEnvironmentFlags))
	http.HandleFunc("/environments/", withCORS(h.HandleEnvironmentFlags))

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func createOrMigrateSchema(db *sql.DB) error {
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS feature_flags (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			app_name TEXT NOT NULL DEFAULT 'default',
			environment TEXT NOT NULL CHECK(environment IN ('prod', 'staging')),
			key TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active', 'deprecated')),
			enabled BOOLEAN NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`); err != nil {
		return err
	}

	cols, err := tableColumns(db, "feature_flags")
	if err != nil {
		return err
	}

	if _, ok := cols["environment"]; !ok {
		if err := rebuildFeatureFlagsTable(db, cols); err != nil {
			return err
		}
		cols, err = tableColumns(db, "feature_flags")
		if err != nil {
			return err
		}
	}

	if _, ok := cols["app_name"]; !ok {
		if err := rebuildFeatureFlagsTable(db, cols); err != nil {
			return err
		}
		cols, err = tableColumns(db, "feature_flags")
		if err != nil {
			return err
		}
	}

	if _, ok := cols["status"]; !ok {
		if err := rebuildFeatureFlagsTable(db, cols); err != nil {
			return err
		}
	}

	if _, err := db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS uq_feature_flags_app_environment_key
		ON feature_flags(app_name, environment, key);
	`); err != nil {
		return err
	}

	if _, err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_feature_flags_app_environment
		ON feature_flags(app_name, environment);
	`); err != nil {
		return err
	}

	return nil
}

func tableColumns(db *sql.DB, table string) (map[string]struct{}, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s);", table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols := map[string]struct{}{}
	for rows.Next() {
		var cid int
		var name string
		var colType string
		var notNull int
		var defaultVal sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &colType, &notNull, &defaultVal, &pk); err != nil {
			return nil, err
		}
		cols[strings.ToLower(name)] = struct{}{} // empty struct to save memory
	}

	return cols, rows.Err()
}

func rebuildFeatureFlagsTable(db *sql.DB, oldCols map[string]struct{}) error {
	if _, err := db.Exec(`
		ALTER TABLE feature_flags RENAME TO feature_flags_old;
	`); err != nil {
		return err
	}

	if _, err := db.Exec(`
		CREATE TABLE feature_flags (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			app_name TEXT NOT NULL DEFAULT 'default',
			environment TEXT NOT NULL CHECK(environment IN ('prod', 'staging')),
			key TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active', 'deprecated')),
			enabled BOOLEAN NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`); err != nil {
		return err
	}

	selectAppName := "'default'"
	if _, ok := oldCols["app_name"]; ok {
		selectAppName = "app_name"
	}

	selectStatus := "'active'"
	if _, ok := oldCols["status"]; ok {
		selectStatus = "status"
	}

	selectCreatedAt := "CURRENT_TIMESTAMP"
	if _, ok := oldCols["created_at"]; ok {
		selectCreatedAt = "created_at"
	}

	selectUpdatedAt := "CURRENT_TIMESTAMP"
	if _, ok := oldCols["updated_at"]; ok {
		selectUpdatedAt = "updated_at"
	}

	if _, err := db.Exec(fmt.Sprintf(`
		INSERT INTO feature_flags (id, app_name, environment, key, status, enabled, created_at, updated_at)
		SELECT id, %s, 'prod', key, %s, enabled, %s, %s
		FROM feature_flags_old;
	`, selectAppName, selectStatus, selectCreatedAt, selectUpdatedAt)); err != nil {
		return err
	}

	_, err := db.Exec(`DROP TABLE feature_flags_old;`)
	return err
}
