package bot

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"uraka/i18n"
	"uraka/models"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const (
	// Telegram message limit is 4096 characters
	telegramMessageLimit = 4000
)

// handleReportCommand generates and sends report
func (b *Bot) handleReportCommand(msg *tgbotapi.Message) {
	msgs := b.getMessages(msg.From.ID)

	var days []time.Time

	// In demo mode, use today's date; otherwise use tracking days
	if b.demoMode {
		now := time.Now().In(b.config.TimeZone)
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, b.config.TimeZone)
		days = []time.Time{today}
	} else {
		// Get activities for tracking days
		days = []time.Time{
			time.Date(2025, 11, 17, 0, 0, 0, 0, b.config.TimeZone),
			time.Date(2025, 11, 18, 0, 0, 0, 0, b.config.TimeZone),
			time.Date(2025, 11, 19, 0, 0, 0, 0, b.config.TimeZone),
		}
	}

	activitiesMap, err := b.db.GetActivitiesForDays(msg.From.ID, days)
	if err != nil {
		b.sendMessage(msg.Chat.ID, msgs.ReportError)
		return
	}

	// Generate report
	report := b.generateReport(days, activitiesMap, msgs)

	// Check if report has content beyond just the title
	reportWithoutTitle := strings.TrimPrefix(report, fmt.Sprintf("# %s\n\n", msgs.ReportTitle))
	if len(strings.TrimSpace(reportWithoutTitle)) == 0 {
		b.sendMessage(msg.Chat.ID, msgs.NoData)
		return
	}

	// If report is too long, use Telegraph or send as file
	if len(report) > telegramMessageLimit {
		b.sendLongReport(msg.Chat.ID, report, msgs)
	} else {
		b.sendMessage(msg.Chat.ID, report)
	}
}

// sendLongReport sends report via Telegraph or as MD file
func (b *Bot) sendLongReport(chatID int64, report string, msgs i18n.Messages) {
	// Try Telegraph first
	title := msgs.ReportTitle
	url, err := b.telegraph.CreatePage(title, report)
	if err == nil {
		message := fmt.Sprintf("%s\n\n%s", msgs.ReportTitle, url)
		b.sendMessage(chatID, message)
		return
	}

	log.Printf("Failed to create Telegraph page: %v, falling back to file", err)

	// Fallback: send as MD file
	b.sendReportAsFile(chatID, report, msgs)
}

// sendReportAsFile sends report as Markdown file
func (b *Bot) sendReportAsFile(chatID int64, report string, msgs i18n.Messages) {
	// Create temporary file
	filename := fmt.Sprintf("report_%d.md", time.Now().Unix())
	file, err := os.Create(filename)
	if err != nil {
		log.Printf("Failed to create file: %v", err)
		b.sendMessage(chatID, msgs.ReportError)
		return
	}
	defer os.Remove(filename) // Clean up after sending
	defer file.Close()

	_, err = file.WriteString(report)
	if err != nil {
		log.Printf("Failed to write to file: %v", err)
		b.sendMessage(chatID, msgs.ReportError)
		return
	}
	file.Close()

	// Send file
	doc := tgbotapi.NewDocument(chatID, tgbotapi.FilePath(filename))
	doc.Caption = msgs.ReportTitle
	if err := b.sendWithRetry(doc, 5); err != nil {
		log.Printf("Failed to send file after retries: %v", err)
		b.sendMessage(chatID, msgs.ReportError)
	}
}

// generateReport creates a formatted report
func (b *Bot) generateReport(days []time.Time, activitiesMap map[time.Time][]models.Activity, msgs i18n.Messages) string {
	var report strings.Builder

	report.WriteString(fmt.Sprintf("# %s\n\n", msgs.ReportTitle))

	hasContent := false
	for _, day := range days {
		activities := activitiesMap[day]
		if len(activities) == 0 {
			continue
		}

		hasContent = true
		dayStr := day.Format("02.01.2006")
		report.WriteString(fmt.Sprintf("## %s\n\n", fmt.Sprintf(msgs.ReportDayHeader, dayStr)))
		report.WriteString(strings.Repeat("─", 40))
		report.WriteString("\n\n")

		// Sort activities by time
		sort.Slice(activities, func(i, j int) bool {
			return activities[i].Time.Before(activities[j].Time)
		})

		for _, activity := range activities {
			timeStr := activity.Time.Format("15:04")
			report.WriteString(fmt.Sprintf("### %s\n\n", fmt.Sprintf(msgs.ReportTimePrefix, timeStr)))
			report.WriteString(fmt.Sprintf("%s\n\n", activity.Response))
		}

		report.WriteString("\n")
	}

	// If no content, return empty string (will be handled by caller)
	if !hasContent {
		return ""
	}

	return report.String()
}
