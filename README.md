# TeleBot Go High Performance System

Dự án Telegram Bot viết bằng ngôn ngữ **Golang** tối ưu hiệu năng, siêu nhẹ (chỉ tốn ~8MB RAM) và hỗ trợ xử lý Goroutines song song bất đồng bộ.

---

## 🌟 Tại Sao Nên Chọn Telegram Bot Viết Bằng Go?

- ⚡ **Tốc độ thực thi bá đạo**: Biên dịch trực tiếp ra mã máy (Native Binary), tốc độ xử lý request tính bằng mili-giây.
- 💧 **Siêu tiết kiệm RAM VPS**: Chỉ sử dụng từ **5MB - 10MB RAM**, cực kỳ phù hợp cho VPS tài nguyên khiêm tốn.
- 🧵 **Goroutines Concurrency**: Tự động xử lý hàng ngàn request cùng lúc mà không bị nghẽn (No Event Loop Blocking).
- 📦 **Đóng gói đơn giản**: Biên dịch ra 1 file binary duy nhất (`telebot_go`), chỉ cần quăng file lên VPS là chạy ngay, không cần cài đặt Python hay Node.js.

---

## 🚀 Hướng Dẫn Cài Đặt & Biên Dịch (Build)

### 1. Cài đặt Go (Golang)
Tải và cài đặt Golang 1.20+ tại: [golang.org/dl](https://golang.org/dl)

### 2. Tải dependencies và chạy thử (Dev mode)
```bash
cd telebot_go_project

# Cài đặt thư viện telebot.v3
go mod tidy

# Thiết lập Bot Token môi trường
export BOT_TOKEN="1234567890:ABCdefGHIjklMNOpqrsTUVwxyZ"

# Trên Windows PowerShell:
$env:BOT_TOKEN="1234567890:ABCdefGHIjklMNOpqrsTUVwxyZ"

# Chạy bot
go run .
```

### 3. Biên dịch ra file Binary để triển khai VPS (Production)
```bash
# Biên dịch cho Linux VPS:
GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o telebot_go .

# Biên dịch cho Windows:
go build -ldflags="-w -s" -o telebot_go.exe .
```

Sau khi build, bạn thu được **1 file `telebot_go` nhỏ gọn** (~10MB), chỉ cần upload lên VPS Linux và chạy:
```bash
BOT_TOKEN="your_token_here" ./telebot_go
```

---

## 📜 Danh Sách Câu Lệnh (Go Bot Commands)

- `/start`: Hiển thị hướng dẫn & chào mừng.
- `/ping`: Đo độ trễ phản hồi chi tiết theo mili-giây (ms).
- `/me`: Xem thông tin tài khoản Telegram cá nhân.
- `/stats`: Xem thống kê bộ nhớ RAM, số Goroutines đang chạy và thời gian Uptime của Bot.

---

## 🤝 Đóng Góp Phát Triển
Dự án được đồng phát triển bởi **User** & **Antigravity AI**.
