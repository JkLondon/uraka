package database

import (
	"os"
	"testing"
	"time"
)

func TestDB(t *testing.T) {
	// Create temporary database
	dbPath := "test_uraka.db"
	defer os.Remove(dbPath)

	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Test CreateDay
	day := time.Date(2024, 11, 17, 0, 0, 0, 0, time.UTC)
	startTime := time.Date(2024, 11, 17, 9, 0, 0, 0, time.UTC)
	err = db.CreateDay(day, startTime)
	if err != nil {
		t.Fatalf("Failed to create day: %v", err)
	}

	// Test GetActiveDay
	activeDay, err := db.GetActiveDay(123)
	if err != nil {
		t.Fatalf("Failed to get active day: %v", err)
	}
	if activeDay == nil {
		t.Fatal("Expected active day, got nil")
	}
	if !activeDay.Equal(day) {
		t.Errorf("Expected day %v, got %v", day, activeDay)
	}

	// Test SaveActivity
	responseTime := time.Date(2024, 11, 17, 9, 15, 0, 0, time.UTC)
	err = db.SaveActivity(123, day, responseTime, "Работал над проектом")
	if err != nil {
		t.Fatalf("Failed to save activity: %v", err)
	}

	// Test GetActivitiesForDay
	activities, err := db.GetActivitiesForDay(123, day)
	if err != nil {
		t.Fatalf("Failed to get activities: %v", err)
	}
	if len(activities) != 1 {
		t.Fatalf("Expected 1 activity, got %d", len(activities))
	}
	if activities[0].Response != "Работал над проектом" {
		t.Errorf("Expected response 'Работал над проектом', got '%s'", activities[0].Response)
	}

	// Test MarkDayEnded
	endTime := time.Date(2024, 11, 17, 22, 0, 0, 0, time.UTC)
	err = db.MarkDayEnded(day, endTime)
	if err != nil {
		t.Fatalf("Failed to mark day as ended: %v", err)
	}

	// Test IsDayEnded
	ended, err := db.IsDayEnded(day)
	if err != nil {
		t.Fatalf("Failed to check if day ended: %v", err)
	}
	if !ended {
		t.Error("Expected day to be ended")
	}

	// Test GetActiveDay after ending
	activeDay, err = db.GetActiveDay(123)
	if err != nil {
		t.Fatalf("Failed to get active day: %v", err)
	}
	if activeDay != nil {
		t.Error("Expected no active day after ending")
	}
}

func TestGetActivitiesForDays(t *testing.T) {
	dbPath := "test_uraka_multi.db"
	defer os.Remove(dbPath)

	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	day1 := time.Date(2024, 11, 17, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2024, 11, 18, 0, 0, 0, 0, time.UTC)

	// Create days
	db.CreateDay(day1, time.Date(2024, 11, 17, 9, 0, 0, 0, time.UTC))
	db.CreateDay(day2, time.Date(2024, 11, 18, 9, 0, 0, 0, time.UTC))

	// Save activities
	db.SaveActivity(123, day1, time.Date(2024, 11, 17, 9, 15, 0, 0, time.UTC), "Activity 1")
	db.SaveActivity(123, day1, time.Date(2024, 11, 17, 9, 30, 0, 0, time.UTC), "Activity 2")
	db.SaveActivity(123, day2, time.Date(2024, 11, 18, 9, 15, 0, 0, time.UTC), "Activity 3")

	// Get activities for multiple days
	days := []time.Time{day1, day2}
	activitiesMap, err := db.GetActivitiesForDays(123, days)
	if err != nil {
		t.Fatalf("Failed to get activities: %v", err)
	}

	if len(activitiesMap[day1]) != 2 {
		t.Errorf("Expected 2 activities for day1, got %d", len(activitiesMap[day1]))
	}
	if len(activitiesMap[day2]) != 1 {
		t.Errorf("Expected 1 activity for day2, got %d", len(activitiesMap[day2]))
	}
}
