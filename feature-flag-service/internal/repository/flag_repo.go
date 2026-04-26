package repository

import (
	"context"
	"database/sql"
	"feature-flag-service/internal/model"
)

type FlagRepository struct {
	db *sql.DB
}

func NewFlagRepository(db *sql.DB) *FlagRepository {
	return &FlagRepository{db: db}
}

func (r *FlagRepository) Create(ctx context.Context, flag model.FeatureFlag) error {
	query := `
		INSERT INTO feature_flags (app_name, environment, key, status, enabled)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query, flag.AppName, flag.Environment, flag.Key, flag.Status, flag.Enabled)
	return err
}

func (r *FlagRepository) UpdateEnabled(ctx context.Context, appName string, environment string, key string, enabled bool) error {
	query := `
		UPDATE feature_flags
		SET enabled = ?, updated_at = CURRENT_TIMESTAMP
		WHERE app_name = ? AND environment = ? AND key = ?
	`
	result, err := r.db.ExecContext(ctx, query, enabled, appName, environment, key)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *FlagRepository) Delete(ctx context.Context, appName string, environment string, key string) error {
	query := `
		DELETE FROM feature_flags
		WHERE app_name = ? AND environment = ? AND key = ?
	`
	result, err := r.db.ExecContext(ctx, query, appName, environment, key)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// GetAll retrieves all feature flags for a given environment, ordered by key in ascending order. It returns an empty slice if no flags are found, ensuring that the caller always receives a valid slice.
func (r *FlagRepository) GetAll(ctx context.Context, appName string, environment string) ([]model.FeatureFlag, error) {
	query := `
		SELECT id, app_name, environment, key, status, enabled, created_at, updated_at
		FROM feature_flags
		WHERE app_name = ? AND environment = ?
		ORDER BY key ASC
	`
	rows, err := r.db.QueryContext(ctx, query, appName, environment)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var flags []model.FeatureFlag
	// Iterate through the result set and scan each row into a FeatureFlag struct, appending it to the flags slice. If any error occurs during scanning, it is returned immediately.
	for rows.Next() {
		var f model.FeatureFlag
		if err := rows.Scan(
			&f.ID,
			&f.AppName,
			&f.Environment,
			&f.Key,
			&f.Status,
			&f.Enabled,
			&f.CreatedAt,
			&f.UpdatedAt,
		); err != nil {
			return nil, err
		}
		flags = append(flags, f)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if flags == nil {
		return []model.FeatureFlag{}, nil
	}

	return flags, nil
}
