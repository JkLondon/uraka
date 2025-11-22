package bot

import (
	"os"
	"strings"
	"testing"
	"time"

	"uraka/config"
	"uraka/database"
	"uraka/i18n"
)

func TestIsStopWord(t *testing.T) {
	cfg := &config.Config{TimeZone: time.UTC}
	db, _ := database.NewDB("test_bot.db")
	defer os.Remove("test_bot.db")
	defer db.Close()

	bot := &Bot{config: cfg, db: db}

	tests := []struct {
		input    string
		expected bool
	}{
		// Russian stop words
		{"ложусь спать", true},
		{"ЛОЖУСЬ СПАТЬ", true},
		{"Ложусь Спать", true},
		{"ложусьспать", true},
		{"ложусь  спать", false}, // extra space
		{"ложусь спать!", false},
		// English stop words
		{"going to sleep", true},
		{"GOING TO SLEEP", true},
		{"Going To Sleep", true},
		{"goingtosleep", true},
		{"going to bed", true},
		{"goingtobed", true},
		{"good night", true},
		{"goodnight", true},
		{"Good Night", true},
		// Non-stop words
		{"работал", false},
		{"working", false},
		{"", false},
	}

	for _, tt := range tests {
		result := bot.isStopWord(tt.input)
		if result != tt.expected {
			t.Errorf("isStopWord(%q) = %v, expected %v", tt.input, result, tt.expected)
		}
	}
}

func TestGetNextReminderTime(t *testing.T) {
	madridTZ, _ := time.LoadLocation("Europe/Madrid")
	cfg := &config.Config{TimeZone: madridTZ}
	db, _ := database.NewDB("test_bot.db")
	defer os.Remove("test_bot.db")
	defer db.Close()

	bot := &Bot{config: cfg, db: db}

	// Test before 9 AM
	activeDay := time.Date(2024, 11, 17, 0, 0, 0, 0, madridTZ)
	now := time.Date(2024, 11, 17, 8, 30, 0, 0, madridTZ)
	next := bot.getNext15MinuteTime(now, activeDay)
	expected := time.Date(2024, 11, 17, 9, 0, 0, 0, madridTZ)
	if !next.Equal(expected) {
		t.Errorf("Expected %v, got %v", expected, next)
	}

	// Test at 9:05 AM - should be 9:15
	now = time.Date(2024, 11, 17, 9, 5, 0, 0, madridTZ)
	next = bot.getNext15MinuteTime(now, activeDay)
	expected = time.Date(2024, 11, 17, 9, 15, 0, 0, madridTZ)
	if !next.Equal(expected) {
		t.Errorf("Expected %v, got %v", expected, next)
	}

	// Test at 9:20 AM - should be 9:30
	now = time.Date(2024, 11, 17, 9, 20, 0, 0, madridTZ)
	next = bot.getNext15MinuteTime(now, activeDay)
	expected = time.Date(2024, 11, 17, 9, 30, 0, 0, madridTZ)
	if !next.Equal(expected) {
		t.Errorf("Expected %v, got %v", expected, next)
	}

	// Test at 9:50 AM - should be 10:00
	now = time.Date(2024, 11, 17, 9, 50, 0, 0, madridTZ)
	next = bot.getNext15MinuteTime(now, activeDay)
	expected = time.Date(2024, 11, 17, 10, 0, 0, 0, madridTZ)
	if !next.Equal(expected) {
		t.Errorf("Expected %v, got %v", expected, next)
	}

	// Test at exactly 9:00 - should be 9:15
	now = time.Date(2024, 11, 17, 9, 0, 0, 0, madridTZ)
	next = bot.getNext15MinuteTime(now, activeDay)
	expected = time.Date(2024, 11, 17, 9, 15, 0, 0, madridTZ)
	if !next.Equal(expected) {
		t.Errorf("Expected %v, got %v", expected, next)
	}
}

func TestGenerateReport(t *testing.T) {
	madridTZ, _ := time.LoadLocation("Europe/Madrid")
	cfg := &config.Config{TimeZone: madridTZ}
	db, _ := database.NewDB("test_report.db")
	defer os.Remove("test_report.db")
	defer db.Close()

	bot := &Bot{config: cfg, db: db}

	day1 := time.Date(2024, 11, 17, 0, 0, 0, 0, madridTZ)
	day2 := time.Date(2024, 11, 18, 0, 0, 0, 0, madridTZ)

	// Save activities to database
	db.SaveActivity(123, day1, time.Date(2024, 11, 17, 9, 15, 0, 0, madridTZ), "Работал")
	db.SaveActivity(123, day1, time.Date(2024, 11, 17, 9, 30, 0, 0, madridTZ), "Читал")
	db.SaveActivity(123, day2, time.Date(2024, 11, 18, 9, 15, 0, 0, madridTZ), "Писал код")

	// Get activities from database
	days := []time.Time{day1, day2}
	activitiesMap, err := db.GetActivitiesForDays(123, days)
	if err != nil {
		t.Fatalf("Failed to get activities: %v", err)
	}

	// Test that report generation doesn't crash
	msgs := i18n.GetMessages(i18n.English)
	report := bot.generateReport(days, activitiesMap, msgs)

	// Check that report contains expected content
	if !strings.Contains(report, "17.11.2024") {
		t.Error("Report should contain date 17.11.2024")
	}
	if !strings.Contains(report, "18.11.2024") {
		t.Error("Report should contain date 18.11.2024")
	}
	if !strings.Contains(report, "Работал") {
		t.Error("Report should contain activity 'Работал'")
	}
}
