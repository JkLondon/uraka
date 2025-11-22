package bot

import (
	"uraka/i18n"
)

// getUserLanguage detects user's language preference
// For now, defaults to English, but can be extended to store user preference
func (b *Bot) getUserLanguage(userID int64) i18n.Language {
	// TODO: Store user language preference in database
	// For now, default to English
	return i18n.English
}

// getMessages returns messages for user's language
func (b *Bot) getMessages(userID int64) i18n.Messages {
	lang := b.getUserLanguage(userID)
	return i18n.GetMessages(lang)
}
