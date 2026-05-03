func (d *Dispatcher) handleMessage(message *tgbotapi.Message) {

	logger.Info("Incoming: " + message.Text)

	msg := tgbotapi.NewMessage(
		message.Chat.ID,
		message.Text,
	)

	msg.ReplyToMessageID = message.MessageID

	_, err := d.bot.Send(msg)

	if err != nil {
		logger.Error(err.Error())
	}

}
