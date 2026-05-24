package store

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"
)

const (
	SettingActiveWorkers        = "active_workers"
	SettingDoctorMaxConcurrency = "doctor_max_concurrency"
	DefaultActiveWorkers        = 1
	DefaultDoctorMaxConcurrency = 4
)

func GetSetting(ctx context.Context, db *sql.DB, key string) (string, error) {
	var value string
	err := db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?;", key).Scan(&value)
	if err != nil {
		return "", err
	}
	return value, nil
}

func UpdateSetting(ctx context.Context, db *sql.DB, key string, value string) error {
	timeStr := FormatDBTime(time.Now().UTC())
	_, err := db.ExecContext(ctx, `
		INSERT INTO settings (key, value, created_at, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET
			value = excluded.value,
			updated_at = excluded.updated_at;
	`, key, value, timeStr, timeStr)
	return err
}

func GetActiveWorkers(ctx context.Context, db *sql.DB) (int, error) {
	return getPositiveIntSetting(ctx, db, SettingActiveWorkers, DefaultActiveWorkers)
}

func GetDoctorMaxConcurrency(ctx context.Context, db *sql.DB) (int, error) {
	return getPositiveIntSetting(ctx, db, SettingDoctorMaxConcurrency, DefaultDoctorMaxConcurrency)
}

func getPositiveIntSetting(ctx context.Context, db *sql.DB, key string, fallback int) (int, error) {
	val, err := GetSetting(ctx, db, key)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fallback, nil
		}
		return 0, err
	}
	count, err := strconv.Atoi(val)
	if err != nil {
		return fallback, nil
	}
	if count <= 0 {
		return fallback, nil
	}
	return count, nil
}
