package i18n

import (
	"strings"
)

// Language represents supported languages
type Language string

const (
	Russian Language = "ru"
	English Language = "en"
	Default Language = English
)

// Messages holds all translatable strings
type Messages struct {
	Greeting           string
	ReminderQuestion   string
	Saved              string
	DayEnded           string
	DayEndedDemo       string
	DemoActivated      string
	DemoNotEnabled     string
	DemoNextNotStarted string
	UnknownCommand     string
	ReportError        string
	NoData             string
	ReportTitle        string
	ReportDayHeader    string
	ReportTimePrefix   string
}

// GetMessages returns messages for a given language
func GetMessages(lang Language) Messages {
	switch lang {
	case English:
		return englishMessages
	case Russian:
		return russianMessages
	default:
		return russianMessages
	}
}

// DetectLanguage detects language from text (simple heuristic)
func DetectLanguage(text string) Language {
	// Check for common English words
	englishWords := []string{"the", "and", "or", "but", "in", "on", "at", "to", "for", "of", "with", "by"}
	lowerText := strings.ToLower(text)
	for _, word := range englishWords {
		if strings.Contains(lowerText, " "+word+" ") || strings.HasPrefix(lowerText, word+" ") {
			return English
		}
	}
	return Russian
}

var russianMessages = Messages{
	Greeting:           "Привет! Я бот для трекинга продуктивности. Буду спрашивать каждые 15 минут, что ты делал.",
	ReminderQuestion:   "Что ты делал последние 15 минут?",
	Saved:              "✓ Сохранено",
	DayEnded:           "День завершен. Завтра в 9:00 начнется новый день трекинга.",
	DayEndedDemo:       "Демо-день завершен. Используй /report для просмотра отчета.",
	DemoActivated:      "🎭 Демо-режим активирован",
	DemoNotEnabled:     "Демо-режим не включен",
	DemoNextNotStarted: "Сначала активируй демо-режим командой /demo",
	UnknownCommand:     "Неизвестная команда",
	ReportError:        "Ошибка при получении данных",
	NoData:             "Нет данных за указанные дни",
	ReportTitle:        "📊 Отчет о продуктивности",
	ReportDayHeader:    "📅 %s",
	ReportTimePrefix:   "⏰ %s",
}

var englishMessages = Messages{
	Greeting:           "Hi! I'm a productivity tracking bot. I'll ask every 15 minutes what you've been doing.",
	ReminderQuestion:   "What did you do in the last 15 minutes?",
	Saved:              "✓ Saved",
	DayEnded:           "Day ended. Tomorrow at 9:00 AM a new tracking day will begin.",
	DayEndedDemo:       "Demo day ended. Use /report to view the report.",
	DemoActivated:      "🎭 Demo mode activated",
	DemoNotEnabled:     "Demo mode is not enabled",
	DemoNextNotStarted: "First activate demo mode with /demo command",
	UnknownCommand:     "Unknown command",
	ReportError:        "Error retrieving data",
	NoData:             "No data for the specified days",
	ReportTitle:        "📊 Productivity Report",
	ReportDayHeader:    "📅 %s",
	ReportTimePrefix:   "⏰ %s",
}
