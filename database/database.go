package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"uraka/models"
)

// DB wraps database connection
type DB struct {
	conn *sql.DB
}

// NewDB creates a new database connection
func NewDB(path string) (*DB, error) {
	conn, err := sql.Open("sqlite3", path+"?_foreign_keys=1")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}
	if err := db.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return db, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.conn.Close()
}

// initSchema creates necessary tables
func (db *DB) initSchema() error {
	activitiesTable := `
	CREATE TABLE IF NOT EXISTS activities (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		day DATE NOT NULL,
		time TIMESTAMP NOT NULL,
		response TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	daysTable := `
	CREATE TABLE IF NOT EXISTS days (
		date DATE PRIMARY KEY,
		start_time TIMESTAMP NOT NULL,
		end_time TIMESTAMP,
		active INTEGER NOT NULL DEFAULT 1
	);`

	_, err := db.conn.Exec(activitiesTable)
	if err != nil {
		return fmt.Errorf("failed to create activities table: %w", err)
	}

	_, err = db.conn.Exec(daysTable)
	if err != nil {
		return fmt.Errorf("failed to create days table: %w", err)
	}

	return nil
}

// SaveActivity saves a user's activity response
func (db *DB) SaveActivity(userID int64, day time.Time, responseTime time.Time, response string) error {
	dayStr := day.Format("2006-01-02")
	timeStr := responseTime.Format(time.RFC3339)
	query := `
		INSERT INTO activities (user_id, day, time, response)
		VALUES (?, ?, ?, ?)`

	_, err := db.conn.Exec(query, userID, dayStr, timeStr, response)
	return err
}

// GetActivitiesForDay returns all activities for a specific day
func (db *DB) GetActivitiesForDay(userID int64, day time.Time) ([]models.Activity, error) {
	dayStr := day.Format("2006-01-02")
	query := `
		SELECT id, user_id, day, time, response, created_at
		FROM activities
		WHERE user_id = ? AND day = ?
		ORDER BY time ASC`

	rows, err := db.conn.Query(query, userID, dayStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var activities []models.Activity
	for rows.Next() {
		var a models.Activity
		var dayStr, timeStr, createdAtStr string
		if err := rows.Scan(&a.ID, &a.UserID, &dayStr, &timeStr, &a.Response, &createdAtStr); err != nil {
			return nil, err
		}

		// Try parsing as date first, then as timestamp
		day, err := time.Parse("2006-01-02", dayStr)
		if err != nil {
			// Try parsing as RFC3339 timestamp
			day, err = time.Parse(time.RFC3339, dayStr)
			if err != nil {
				return nil, err
			}
			// Extract date part only
			day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
		}
		a.Day = day

		a.Time, err = time.Parse(time.RFC3339, timeStr)
		if err != nil {
			return nil, err
		}

		a.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
		if err != nil {
			return nil, err
		}

		activities = append(activities, a)
	}

	return activities, rows.Err()
}

// GetActivitiesForDays returns activities for multiple days
func (db *DB) GetActivitiesForDays(userID int64, days []time.Time) (map[time.Time][]models.Activity, error) {
	result := make(map[time.Time][]models.Activity)
	for _, day := range days {
		activities, err := db.GetActivitiesForDay(userID, day)
		if err != nil {
			return nil, err
		}
		result[day] = activities
	}
	return result, nil
}

// MarkDayEnded marks a day as ended
func (db *DB) MarkDayEnded(day time.Time, endTime time.Time) error {
	dayStr := day.Format("2006-01-02")
	endTimeStr := endTime.Format(time.RFC3339)
	query := `UPDATE days SET end_time = ?, active = 0 WHERE date = ?`
	_, err := db.conn.Exec(query, endTimeStr, dayStr)
	return err
}

// CreateDay creates a new tracking day
func (db *DB) CreateDay(day time.Time, startTime time.Time) error {
	dayStr := day.Format("2006-01-02")
	startTimeStr := startTime.Format(time.RFC3339)
	query := `
		INSERT OR REPLACE INTO days (date, start_time, active)
		VALUES (?, ?, 1)`
	_, err := db.conn.Exec(query, dayStr, startTimeStr)
	return err
}

// GetActiveDay returns the currently active day for a user
func (db *DB) GetActiveDay(userID int64) (*time.Time, error) {
	query := `
		SELECT date FROM days
		WHERE active = 1
		ORDER BY date DESC
		LIMIT 1`

	var dayStr string
	err := db.conn.QueryRow(query).Scan(&dayStr)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Try parsing as date first, then as timestamp
	day, err := time.Parse("2006-01-02", dayStr)
	if err != nil {
		// Try parsing as RFC3339 timestamp
		day, err = time.Parse(time.RFC3339, dayStr)
		if err != nil {
			return nil, err
		}
		// Extract date part only
		day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	}

	return &day, nil
}

// IsDayEnded checks if a day has been ended
func (db *DB) IsDayEnded(day time.Time) (bool, error) {
	dayStr := day.Format("2006-01-02")
	query := `SELECT end_time FROM days WHERE date = ? AND active = 0`
	var endTimeStr sql.NullString
	err := db.conn.QueryRow(query, dayStr).Scan(&endTimeStr)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return endTimeStr.Valid, nil
}
