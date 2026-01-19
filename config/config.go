package config

import (
	"log"
	"os"
	"strconv"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

type Config struct {
	DatabaseDSN    string
	JWTSecret      string
	RateLimitRPS   float64
	RateLimitBurst int
}

func Load() *Config {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		log.Fatal("DATABASE_DSN required")
	}
	jwt := os.Getenv("JWT_SECRET")
	if jwt == "" {
		log.Fatal("JWT_SECRET required")
	}
	rps := 5.0
	if v := os.Getenv("RATE_LIMIT_RPS"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			rps = f
		}
	}
	burst := 10
	if v := os.Getenv("RATE_LIMIT_BURST"); v != "" {
		if b, err := strconv.Atoi(v); err == nil {
			burst = b
		}
	}
	return &Config{DatabaseDSN: dsn, JWTSecret: jwt, RateLimitRPS: rps, RateLimitBurst: burst}
}

func InitDB(dsn string) *gorm.DB {
	dial := sqlserver.Open(dsn)
	gdb, err := gorm.Open(dial, &gorm.Config{})
	if err != nil {
		log.Fatalf("cannot connect to db: %v", err)
	}
	return gdb
}
