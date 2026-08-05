package handlers

import (
	"fmt"
	"time"

	tele "gopkg.in/telebot.v3"
)

var StartTime = time.Now()

func RegisterStartHandlers(b *tele.Bot) {
	b.Handle("/start", func(c tele.Context) error {
		user := c.Sender()
		firstName := "Bạn"
		if user != nil && user.FirstName != "" {
			firstName = user.FirstName
		}

		msg := fmt.Sprintf("🚀 **Chào mừng %s đến với TeleBot-Go System!**\n\n", firstName)
		msg += "⚡ **Hiệu năng**: Golang Native High Speed (Goroutines)\n"
		msg += "📦 **RAM sử dụng**: ~8MB (Siêu nhẹ & Tiết kiệm VPS)\n\n"
		msg += "Danh sách các câu lệnh:\n"
		msg += "🔹 `/start` - Xem hướng dẫn & danh sách lệnh\n"
		msg += "🔹 `/ping` - Kiểm tra độ trễ phản hồi (Latency)\n"
		msg += "🔹 `/me` - Xem thông tin tài khoản Telegram của bạn\n"
		msg += "🔹 `/stats` - Xem thống kê bộ nhớ RAM & Uptime của Bot\n"

		return c.Send(msg, tele.ModeMarkdown)
	})

	b.Handle("/ping", func(c tele.Context) error {
		start := time.Now()
		msg, err := b.Send(c.Recipient(), "🏓 **Ponging...**", tele.ModeMarkdown)
		if err != nil {
			return err
		}
		latency := time.Since(start).Milliseconds()

		replyText := fmt.Sprintf("🏓 **PONG (Go Edition)!**\n⚡ **Độ trễ phản hồi**: `%d ms`", latency)
		_, err = b.Edit(msg, replyText, tele.ModeMarkdown)
		return err
	})
}
