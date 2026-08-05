package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"telebot_go_project/handlers"

	tele "gopkg.in/telebot.v3"
)

func main() {
	log.Println("🚀 Đang khởi chạy TeleBot Go High Performance System...")

	cfg := LoadConfig()

	if cfg.BotToken == "" {
		log.Fatal("❌ LỖI: BOT_TOKEN không được để trống! Hãy đặt biến môi trường BOT_TOKEN.")
	}

	pref := tele.Settings{
		Token:  cfg.BotToken,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}

	b, err := tele.NewBot(pref)
	if err != nil {
		log.Fatalf("❌ Lỗi khi khởi tạo Telegram Bot Go: %v", err)
		return
	}

	// Đăng ký các câu lệnh Handlers
	handlers.RegisterStartHandlers(b)
	handlers.RegisterInfoHandlers(b)

	// Xử lý Graceful Shutdown khi tắt bot
	go func() {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
		<-stop
		log.Println("🛑 Đang dừng Telegram Bot Go an toàn...")
		b.Stop()
		log.Println("👋 Bot đã ngắt kết nối hoàn toàn.")
		os.Exit(0)
	}()

	log.Printf("✅ Bot @%s đã sẵn sàng hoạt động (ID: %d)!\n", b.Me.Username, b.Me.ID)
	b.Start()
}
