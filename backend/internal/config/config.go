package config

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port     string
	DBHost   string
	DBPort   string
	DBUser   string
	DBPass   string
	DBName   string
	DBSSLMode string

	RedisHost string
	RedisPort string
	RedisPass string
	RedisDB   string

	JWTSecret string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		Port:      getEnv("PORT", "8080"),
		DBHost:    getEnv("DB_HOST", "localhost"),
		DBPort:    getEnv("DB_PORT", "5432"),
		DBUser:    getEnv("DB_USER", "postgres"),
		DBPass:    getEnv("DB_PASS", "postgres"),
		DBName:    getEnv("DB_NAME", "vue_go_app"),
		DBSSLMode: getEnv("DB_SSLMODE", "disable"),

		RedisHost: getEnv("REDIS_HOST", "localhost"),
		RedisPort: getEnv("REDIS_PORT", "6379"),
		RedisPass: getEnv("REDIS_PASS", ""),
		RedisDB:   getEnv("REDIS_DB", "0"),

		JWTSecret: jwtSecret(),
	}
}

// jwtSecret 读取 JWT_SECRET；未配置时随机生成 256 位强密钥（不可预测，无法伪造 token）。
// 随机密钥每次重启都会变化，全部登录态失效，生产环境应配置固定的 JWT_SECRET。
func jwtSecret() string {
	if v := os.Getenv("JWT_SECRET"); v != "" {
		if len(v) < 32 {
			log.Println("⚠️ JWT_SECRET 长度不足 32 字符，建议使用更长的随机密钥")
		}
		return v
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		log.Fatal("❌ 生成随机 JWT 密钥失败:", err)
	}
	log.Println("⚠️ 未设置 JWT_SECRET，已随机生成临时密钥；重启后所有登录态将失效，生产环境请在 .env 配置固定的 JWT_SECRET")
	return hex.EncodeToString(buf)
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
