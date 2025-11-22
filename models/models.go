package models

import "time"

// Activity represents a user's activity entry
type Activity struct {
	ID        int64
	UserID    int64
	Day       time.Time // Date only (time set to 00:00:00)
	Time      time.Time // Full timestamp when the activity was recorded
	Response  string
	CreatedAt time.Time
}

// Day represents a tracking day
type Day struct {
	Date      time.Time
	StartTime time.Time  // When tracking started (9:00 AM Madrid time)
	EndTime   *time.Time // When "ложусь спать" was sent (nil if not ended)
	Active    bool
}
