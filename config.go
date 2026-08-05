package main

import (
	"log"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	BotToken string
	AdminIDs []int64
	AppName  string
	Version  string
}

func LoadConfig() *Config {
	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		// Fallback check or default for testing
		log.Println("⚠️ CHÚ Ý: Chưa tìm thấy biến môi trường BOT_TOKEN!")
	}

	adminIDsRaw := os.Getenv("ADMIN_IDS")
	var adminIDs []int64
	if adminIDsRaw != "" {
		parts := strings.Split(adminIDsRaw, ",")
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if id, err := strconv.ParseInt(p, 10, 64); err == nil {
				adminIDs = append(adminIDs, id)
			}
		}
	}

	return &Config{
		BotToken: token,
		AdminIDs: adminIDs,
		AppName:  "TeleBot-Go High Performance Bot",
		Version:  "1.0.0",
	}
}

func (c *Config) IsAdmin(userID int64) bool {
	if len(c.AdminIDs) == 0 {
		return true // Nếu không cấu hình Admin thì mặc định cho phép
	}
	for _, id := range c.AdminIDs {
		if id == userID {
			return true
		}
	}
	return false
}
