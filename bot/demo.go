package bot

import (
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// DemoState tracks demo state
type DemoState struct {
	reminderCount int
	chatID        int64
	day           time.Time
	started       bool
}

var demoState *DemoState

// handleDemoCommand handles demo mode commands
func (b *Bot) handleDemoCommand(msg *tgbotapi.Message) {
	msgs := b.getMessages(msg.From.ID)

	if demoState == nil {
		now := time.Now().In(b.config.TimeZone)
		demoDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, b.config.TimeZone)
		demoState = &DemoState{
			chatID:  msg.Chat.ID,
			day:     demoDay,
			started: true,
		}

		// Create demo day in database
		startTime := time.Date(demoDay.Year(), demoDay.Month(), demoDay.Day(), 9, 0, 0, 0, b.config.TimeZone)
		err := b.db.CreateDay(demoDay, startTime)
		if err != nil {
			log.Printf("Failed to create demo day: %v", err)
		}
	}

	// Send first fake reminder
	b.sendMessage(msg.Chat.ID, msgs.DemoActivated)
	b.sendMessage(msg.Chat.ID, msgs.ReminderQuestion)
	demoState.reminderCount = 1
}

// handleDemoNextCommand handles /demo_next command
func (b *Bot) handleDemoNextCommand(msg *tgbotapi.Message) {
	msgs := b.getMessages(msg.From.ID)

	if demoState == nil || !demoState.started {
		b.sendMessage(msg.Chat.ID, msgs.DemoNextNotStarted)
		return
	}

	b.sendMessage(msg.Chat.ID, msgs.ReminderQuestion)
	demoState.reminderCount++
	log.Printf("Demo reminder #%d sent", demoState.reminderCount)
}

// TriggerDemoReminder sends a demo reminder (called manually for testing)
func (b *Bot) TriggerDemoReminder() {
	if !b.demoMode || demoState == nil || !demoState.started {
		return
	}

	msgs := b.getMessages(0) // Use default language
	b.sendMessage(demoState.chatID, msgs.ReminderQuestion)
	demoState.reminderCount++
	log.Printf("Demo reminder #%d sent", demoState.reminderCount)
}

// GetDemoState returns current demo state
func (b *Bot) GetDemoState() *DemoState {
	return demoState
}
