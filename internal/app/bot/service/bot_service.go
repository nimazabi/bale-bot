package service

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	// "github.com/nimazabi/bale-bot/internal/app/bot/types"
)

// type BotService struct {
// 	bot types.Bot
// }

// func NewBotService(bot types.Bot) *BotService {
// 	return &BotService{
// 		bot: bot,
// 	}
// }

type BotService struct {
	bot *tgbotapi.BotAPI
}

func NewBotService(bot *tgbotapi.BotAPI) *BotService {
	return &BotService{
		bot: bot,
	}
}

// Send plain text
func (s *BotService) SendText(chatID int64, text string) error {
	msg := tgbotapi.NewMessage(chatID, text)
	_, err := s.bot.Send(msg)
	return err
}

// Send an image/photo
func (s *BotService) SendPhoto(chatID int64, file tgbotapi.RequestFileData, caption string) error {
	photo := tgbotapi.NewPhoto(chatID, file)
	photo.Caption = caption

	_, err := s.bot.Send(photo)
	return err
}

func (s *BotService) SendPhotoByID(chatID int64, fileID string, caption string) error {
	photo := tgbotapi.NewPhoto(chatID, tgbotapi.FileID(fileID))
	photo.Caption = caption

	_, err := s.bot.Send(photo)
	return err
}

// Send a document/file
func (s *BotService) SendDocument(chatID int64, file tgbotapi.RequestFileData, caption string) error {
	doc := tgbotapi.NewDocument(chatID, file)
	doc.Caption = caption
	_, err := s.bot.Send(doc)
	return err
}

// Send keyboard menu
func (s *BotService) SendKeyboard(chatID int64, text string, buttons [][]string) error {
	keyboard := tgbotapi.NewReplyKeyboard()
	for _, row := range buttons {
		buttonRow := []tgbotapi.KeyboardButton{}
		for _, button := range row {
			buttonRow = append(buttonRow, tgbotapi.NewKeyboardButton(button))
		}
		keyboard.Keyboard = append(keyboard.Keyboard, buttonRow)
	}

	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = keyboard
	_, err := s.bot.Send(msg)
	return err
}

// Send inline buttons
func (s *BotService) SendInlineButtons(chatID int64, text string, data [][]struct{ Text, Data string }) error {
	inlineKeyboard := tgbotapi.NewInlineKeyboardMarkup()
	for _, row := range data {
		buttonRow := []tgbotapi.InlineKeyboardButton{}
		for _, btn := range row {
			buttonRow = append(buttonRow, tgbotapi.NewInlineKeyboardButtonData(btn.Text, btn.Data))
		}
		inlineKeyboard.InlineKeyboard = append(inlineKeyboard.InlineKeyboard, buttonRow)
	}
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = inlineKeyboard
	_, err := s.bot.Send(msg)
	return err
}

// Threaded reply
func (s *BotService) SendThreadedReply(chatID int64, replyTo int, text string) error {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyToMessageID = replyTo
	_, err := s.bot.Send(msg)
	return err
}
