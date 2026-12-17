package config

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	JWTExpireH     int
	FrontendURL    string
	PostStorageDir string
	UploadDir      string
	RedisHost      string
	RedisPort      string
	RedisPassword  string
	SMTPHost       string
	SMTPPort       string
	SMTPUser       string
	SMTPPass       string
	CookieSecure   bool
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}

	// Cổng chạy server
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		log.Println("Port not defined in .env")
	}

	// Link frontend, cấu hình cho CORS
	frontendURL := strings.TrimSpace(os.Getenv("FRONTEND_URL"))
	if frontendURL == "" {
		log.Println("Frontend URL not defined in .env")
	}

	// JWT Secret
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Println("JWT Secret not defined in .env")
	}

	// Storage dir: Lưu trữ ảnh, video cho bài viết, cần logic kiểm tra quyền
	storageDir := strings.TrimSpace(os.Getenv("STORAGE_DIR"))
	if storageDir == "" {
		storageDir = "./storage"
		log.Println("Storage dir not defined, set default to ./storage")
	}

	absStorage, err := filepath.Abs(storageDir) // Đường dẫn tuyệt đối
	if err == nil {
		storageDir = absStorage
	}

	// Upload dir: dùng cho ảnh avatar, trang bìa, ko cần bảo mật
	uploadDir := strings.TrimSpace(os.Getenv("UPLOAD_DIR"))
	if uploadDir == "" {
		uploadDir = "./public/uploads"
		log.Println("Upload dir not defined, set default to ./public/uploads")
	}
	absUpload, err := filepath.Abs(uploadDir)
	if err == nil {
		uploadDir = absUpload
	}

	// Redis server
	redisHost := strings.TrimSpace(os.Getenv("REDIS_HOST"))
	if redisHost == "" {
		log.Println("Redis Host not defined")
		redisHost = "127.0.0.1"
	}
	redisPort := strings.TrimSpace(os.Getenv("REDIS_PORT"))
	if redisPort == "" {
		log.Println("Redis port not defined")
		redisPort = "6379"
	}
	redisPassword := strings.TrimSpace(os.Getenv("REDIS_PASSWORD"))
	if redisPassword == "" {
		log.Println("Warning: redis password missing!")
	}

	// Cấu hình mailer để gửi mail cho user xác thực tài khoản
	smtpHost := strings.TrimSpace(os.Getenv("SMTP_HOST"))
	if smtpHost == "" {
		smtpHost = "smtp.gmail.com"
	}
	smtpPort := strings.TrimSpace(os.Getenv("SMTP_PORT"))
	if smtpPort == "" {
		smtpPort = "587"
	}

	return &Config{
		Port:           port,
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		JWTSecret:      jwtSecret,
		JWTExpireH:     7 * 24, // 7 days
		FrontendURL:    frontendURL,
		PostStorageDir: storageDir,
		UploadDir:      uploadDir,
		RedisHost:      redisHost,
		RedisPort:      redisPort,
		RedisPassword:  redisPassword,
		SMTPHost:       smtpHost,
		SMTPPort:       smtpPort,
		SMTPUser:       os.Getenv("SMTP_USER"),
		SMTPPass:       os.Getenv("SMTP_PASS"),
		CookieSecure:   os.Getenv("NODE") == "production",
	}
}
