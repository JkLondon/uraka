package bot

import (
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	"uraka/config"
	"uraka/database"
	"uraka/telegraph"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Bot wraps Telegram bot functionality
type Bot struct {
	api        *tgbotapi.BotAPI
	db         *database.DB
	config     *config.Config
	userID     int64
	reminderCh chan struct{}
	demoMode   bool
	telegraph  *telegraph.TelegraphClient
}

// NewBot creates a new bot instance
func NewBot(cfg *config.Config, db *database.DB) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(cfg.TelegramToken)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot API: %w", err)
	}

	bot := &Bot{
		api:        api,
		db:         db,
		config:     cfg,
		reminderCh: make(chan struct{}, 1),
		demoMode:   cfg.DemoMode,
		telegraph:  telegraph.NewTelegraphClient(),
	}

	return bot, nil
}

// Start starts the bot
func (b *Bot) Start() error {
	log.Printf("Authorized on account %s", b.api.Self.UserName)

	// Start reminder scheduler
	go b.startReminderScheduler()

	// Handle updates with retry logic
	for {
		u := tgbotapi.NewUpdate(0)
		u.Timeout = 60

		updates := b.api.GetUpdatesChan(u)

		// Handle updates
		for update := range updates {
			if update.Message != nil {
				b.handleMessage(update.Message)
			}
		}

		// If channel closes, wait and retry
		log.Printf("Updates channel closed, retrying in 3 seconds...")
		time.Sleep(3 * time.Second)
	}
}

// handleMessage processes incoming messages
func (b *Bot) handleMessage(msg *tgbotapi.Message) {
	// Store user ID on first message and initialize day if needed
	if b.userID == 0 {
		b.userID = msg.From.ID
		// Try to create day if today is a tracking day
		now := time.Now().In(b.config.TimeZone)
		b.checkAndStartNewDay(now)
	}

	text := strings.TrimSpace(msg.Text)

	// Handle commands
	if msg.IsCommand() {
		b.handleCommand(msg)
		return
	}

	// Check for stop word
	if b.isStopWord(text) {
		b.handleStopWord(msg)
		return
	}

	// Handle regular response
	b.handleActivityResponse(msg)
}

// handleCommand processes bot commands
func (b *Bot) handleCommand(msg *tgbotapi.Message) {
	msgs := b.getMessages(msg.From.ID)

	switch msg.Command() {
	case "start":
		b.sendMessage(msg.Chat.ID, msgs.Greeting)
	case "report":
		b.handleReportCommand(msg)
	case "demo":
		if b.demoMode {
			b.handleDemoCommand(msg)
		} else {
			b.sendMessage(msg.Chat.ID, msgs.DemoNotEnabled)
		}
	case "demo_next":
		if b.demoMode {
			b.handleDemoNextCommand(msg)
		} else {
			b.sendMessage(msg.Chat.ID, msgs.DemoNotEnabled)
		}
	default:
		b.sendMessage(msg.Chat.ID, msgs.UnknownCommand)
	}
}

// handleActivityResponse saves user's activity response
// Uses active day instead of current calendar day, so activities continue on same day even past midnight
func (b *Bot) handleActivityResponse(msg *tgbotapi.Message) {
	msgs := b.getMessages(msg.From.ID)
	now := time.Now().In(b.config.TimeZone)

	// Get active day - if there's an active day that hasn't ended, use it
	// Otherwise use current calendar day
	activeDay, err := b.db.GetActiveDay(msg.From.ID)
	if err == nil && activeDay != nil {
		dayEnded, err := b.db.IsDayEnded(*activeDay)
		if err == nil && !dayEnded {
			// Use active day for saving activity
			err := b.db.SaveActivity(msg.From.ID, *activeDay, now, msg.Text)
			if err != nil {
				log.Printf("Failed to save activity: %v", err)
				b.sendMessage(msg.Chat.ID, msgs.ReportError)
				return
			}
			b.sendMessage(msg.Chat.ID, msgs.Saved)
			return
		}
	}

	// No active day or day ended, use current calendar day
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, b.config.TimeZone)
	err = b.db.SaveActivity(msg.From.ID, day, now, msg.Text)
	if err != nil {
		log.Printf("Failed to save activity: %v", err)
		b.sendMessage(msg.Chat.ID, msgs.ReportError)
		return
	}

	b.sendMessage(msg.Chat.ID, msgs.Saved)
}

// handleStopWord processes stop word "ложусь спать"
func (b *Bot) handleStopWord(msg *tgbotapi.Message) {
	msgs := b.getMessages(msg.From.ID)
	now := time.Now().In(b.config.TimeZone)

	// Get active day - use it instead of current calendar day
	// This ensures we end the correct tracking day even if it's past midnight
	activeDay, err := b.db.GetActiveDay(msg.From.ID)
	if err != nil || activeDay == nil {
		// No active day, use current calendar day as fallback
		day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, b.config.TimeZone)
		err := b.db.MarkDayEnded(day, now)
		if err != nil {
			log.Printf("Failed to mark day as ended: %v", err)
			b.sendMessage(msg.Chat.ID, msgs.ReportError)
			return
		}
	} else {
		// Use active day
		err := b.db.MarkDayEnded(*activeDay, now)
		if err != nil {
			log.Printf("Failed to mark day as ended: %v", err)
			b.sendMessage(msg.Chat.ID, msgs.ReportError)
			return
		}
	}

	if b.demoMode {
		b.sendMessage(msg.Chat.ID, msgs.DayEndedDemo)
	} else {
		b.sendMessage(msg.Chat.ID, msgs.DayEnded)
	}
}

// isStopWord checks if text is a stop word (case insensitive)
// Supports both Russian and English stop words
func (b *Bot) isStopWord(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	// Russian stop words
	if lower == "ложусь спать" || lower == "ложусьспать" {
		return true
	}
	// English stop words
	if lower == "going to sleep" || lower == "goingtosleep" ||
		lower == "going to bed" || lower == "goingtobed" ||
		lower == "good night" || lower == "goodnight" {
		return true
	}
	return false
}

// startReminderScheduler starts the reminder scheduler
func (b *Bot) startReminderScheduler() {
	if b.demoMode {
		return // Demo mode uses manual triggers
	}

	for {
		// Wait for user to start conversation
		if b.userID == 0 {
			time.Sleep(30 * time.Second)
			continue
		}

		now := time.Now().In(b.config.TimeZone)

		// Check if we need to start a new day
		b.checkAndStartNewDay(now)

		// Check if current day is active
		activeDay, err := b.db.GetActiveDay(b.userID)
		if err != nil {
			log.Printf("Failed to get active day: %v", err)
			time.Sleep(1 * time.Minute)
			continue
		}

		if activeDay == nil {
			// No active day, wait and check again
			time.Sleep(1 * time.Minute)
			continue
		}

		// Check if day is ended
		dayEnded, err := b.isDayEnded(*activeDay)
		if err != nil {
			log.Printf("Failed to check if day ended: %v", err)
			time.Sleep(1 * time.Minute)
			continue
		}

		if dayEnded {
			// Day ended, wait and check for new day
			time.Sleep(1 * time.Minute)
			continue
		}

		// Double-check day is still active before sending
		dayEnded, _ = b.isDayEnded(*activeDay)
		if dayEnded || b.userID == 0 {
			time.Sleep(1 * time.Minute)
			continue
		}

		// Calculate next reminder time: minutes must be divisible by 15 (9:00, 9:15, 9:30, 9:45, 10:00...)
		// Always start from 9:00 AM on the active day
		day9AM := time.Date(activeDay.Year(), activeDay.Month(), activeDay.Day(), 9, 0, 0, 0, b.config.TimeZone)

		// Check if active day is today or past
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, b.config.TimeZone)
		activeDayDate := time.Date(activeDay.Year(), activeDay.Month(), activeDay.Day(), 0, 0, 0, 0, b.config.TimeZone)

		// If active day is today and before 9:00 AM, wait until 9:00
		if activeDayDate.Equal(today) && now.Before(day9AM) {
			waitDuration := day9AM.Sub(now)
			log.Printf("Before 9:00 AM on active day, waiting until 9:00 (in %v)", waitDuration)
			time.Sleep(waitDuration)
			now = time.Now().In(b.config.TimeZone)
		}

		// If active day is in the past (yesterday), continue with reminders using current time
		// but still tracking for the active day
		// Calculate next 15-minute interval
		nextReminder := b.getNext15MinuteTime(now, *activeDay)
		waitDuration := nextReminder.Sub(now)

		if waitDuration > 0 {
			log.Printf("Next reminder at %s (in %v)", nextReminder.Format("15:04"), waitDuration)
			time.Sleep(waitDuration)
		}

		// Double-check day is still active before sending
		dayEnded, _ = b.isDayEnded(*activeDay)
		if !dayEnded && b.userID != 0 {
			b.sendReminder()
		}
	}
}

// getNext15MinuteTime calculates next time when minutes are divisible by 15
// Starts at 9:00 AM and continues every 15 minutes (9:00, 9:15, 9:30, 9:45, 10:00...)
func (b *Bot) getNext15MinuteTime(now time.Time, activeDay time.Time) time.Time {
	// Check if we're before 9:00 AM on active day
	day9AM := time.Date(activeDay.Year(), activeDay.Month(), activeDay.Day(), 9, 0, 0, 0, b.config.TimeZone)

	if now.Before(day9AM) {
		return day9AM
	}

	// We're past 9:00 AM, find next time when minutes are divisible by 15
	// Use current time (which may be next day) but continue tracking for activeDay
	currentMinutes := now.Minute()
	currentSeconds := now.Second()
	currentNanos := now.Nanosecond()

	// Round down to last 15-minute mark, then add 15 minutes
	roundedMinutes := (currentMinutes / 15) * 15
	nextMinutes := roundedMinutes + 15

	// If we're exactly on a 15-minute mark (and no seconds/nanos), go to next one
	if currentMinutes%15 == 0 && currentSeconds == 0 && currentNanos == 0 {
		nextMinutes = currentMinutes + 15
	}

	if nextMinutes >= 60 {
		// Move to next hour at :00
		return time.Date(now.Year(), now.Month(), now.Day(), now.Hour()+1, 0, 0, 0, b.config.TimeZone)
	}

	return time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), nextMinutes, 0, 0, b.config.TimeZone)
}

// checkAndStartNewDay checks if we need to start tracking a new day
// Only creates a new day if there's no active day or the active day has ended
func (b *Bot) checkAndStartNewDay(now time.Time) {
	// Check if there's an active day that hasn't ended
	activeDay, err := b.db.GetActiveDay(b.userID)
	if err != nil {
		log.Printf("Failed to check active day: %v", err)
		return
	}

	// If there's an active day, check if it's ended
	if activeDay != nil {
		dayEnded, err := b.db.IsDayEnded(*activeDay)
		if err != nil {
			log.Printf("Failed to check if day ended: %v", err)
			return
		}
		// If day is still active, don't create a new one - continue with current day
		if !dayEnded {
			return
		}
	}

	// No active day or current day ended, check if we should start a new tracking day
	trackingDays := []time.Time{
		time.Date(2025, 11, 17, 0, 0, 0, 0, b.config.TimeZone),
		time.Date(2025, 11, 18, 0, 0, 0, 0, b.config.TimeZone),
		time.Date(2025, 11, 19, 0, 0, 0, 0, b.config.TimeZone),
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, b.config.TimeZone)

	isTrackingDay := false
	for _, day := range trackingDays {
		if day.Equal(today) {
			isTrackingDay = true
			break
		}
	}

	if !isTrackingDay {
		return
	}

	// Create new day only if we don't have an active one
	if activeDay == nil || !activeDay.Equal(today) {
		startTime := time.Date(today.Year(), today.Month(), today.Day(), 9, 0, 0, 0, b.config.TimeZone)
		err := b.db.CreateDay(today, startTime)
		if err != nil {
			log.Printf("Failed to create day: %v", err)
			return
		}
		log.Printf("Started tracking day: %s", today.Format("2006-01-02"))
	}
}

// isDayEnded checks if a day has been ended
func (b *Bot) isDayEnded(day time.Time) (bool, error) {
	return b.db.IsDayEnded(day)
}

// isRetryableError checks if error is retryable (network issues)
func (b *Bot) isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// Check for network errors
	if netErr, ok := err.(net.Error); ok {
		return netErr.Timeout() || netErr.Temporary()
	}

	// Check for connection reset errors
	errStr := err.Error()
	return strings.Contains(errStr, "connection reset") ||
		strings.Contains(errStr, "broken pipe") ||
		strings.Contains(errStr, "EOF") ||
		strings.Contains(errStr, "i/o timeout")
}

// sendWithRetry sends a message with retry logic
func (b *Bot) sendWithRetry(msg tgbotapi.Chattable, maxRetries int) error {
	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		_, err := b.api.Send(msg)
		if err == nil {
			return nil
		}

		lastErr = err

		// Only retry on network errors
		if !b.isRetryableError(err) {
			log.Printf("Non-retryable error sending message: %v", err)
			return err
		}

		// Exponential backoff: 1s, 2s, 4s, 8s...
		backoff := time.Duration(1<<uint(attempt)) * time.Second
		if backoff > 10*time.Second {
			backoff = 10 * time.Second
		}

		log.Printf("Retryable error sending message (attempt %d/%d): %v, retrying in %v", attempt+1, maxRetries, err, backoff)
		time.Sleep(backoff)
	}

	log.Printf("Failed to send message after %d attempts: %v", maxRetries, lastErr)
	return lastErr
}

// sendReminder sends reminder message to user
func (b *Bot) sendReminder() {
	if b.userID == 0 {
		return
	}

	msgs := b.getMessages(b.userID)
	msg := tgbotapi.NewMessage(b.userID, msgs.ReminderQuestion)
	if err := b.sendWithRetry(msg, 5); err != nil {
		log.Printf("Failed to send reminder after retries: %v", err)
	}
}

// sendMessage sends a message to chat
func (b *Bot) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if err := b.sendWithRetry(msg, 5); err != nil {
		log.Printf("Failed to send message after retries: %v", err)
	}
}
