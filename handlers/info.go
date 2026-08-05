package handlers

import (
	"fmt"
	"runtime"
	"time"

	tele "gopkg.in/telebot.v3"
)

func RegisterInfoHandlers(b *tele.Bot) {
	b.Handle("/me", func(c tele.Context) error {
		u := c.Sender()
		if u == nil {
			return c.Send("❌ Không tìm thấy thông tin người dùng!")
		}

		username := "@" + u.Username
		if u.Username == "" {
			username = "Chưa đặt"
		}

		isBot := "Không"
		if u.IsBot {
			isBot = "Có"
		}

		msg := fmt.Sprintf(
			"👤 **THÔNG TIN TÀI KHOẢN (GOLANG BOT)**\n"+
				"------------------------------------\n"+
				"🆔 **User ID**: `%d`\n"+
				"📛 **Tên**: `%s %s`\n"+
				"🔗 **Username**: %s\n"+
				"🤖 **Là Bot**: %s\n"+
				"------------------------------------",
			u.ID, u.FirstName, u.LastName, username, isBot,
		)
		return c.Send(msg, tele.ModeMarkdown)
	})

	b.Handle("/stats", func(c tele.Context) error {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)

		allocMB := float64(m.Alloc) / 1024 / 1024
		sysMB := float64(m.Sys) / 1024 / 1024
		numGoroutines := runtime.NumGoroutine()
		uptime := time.Since(StartTime).Truncate(time.Second)

		msg := fmt.Sprintf(
			"📊 **THỐNG KÊ HỆ THỐNG GOLANG BOT**\n"+
				"------------------------------------\n"+
				"⏱️ **Uptime**: `%s`\n"+
				"🧠 **RAM Đang dùng (Alloc)**: `%.2f MB`\n"+
				"💾 **RAM Cấp phát (Sys)**: `%.2f MB`\n"+
				"🧵 **Số Goroutines**: `%d`\n"+
				"🐹 **Go Version**: `%s`\n"+
				"------------------------------------",
			uptime, allocMB, sysMB, numGoroutines, runtime.Version(),
		)
		return c.Send(msg, tele.ModeMarkdown)
	})
}
