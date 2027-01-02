package config

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

type JWTConfig struct {
	Secret    []byte
	ExpiresIn time.Duration
}

func LoadJWTConfig() (JWTConfig, error) {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if secret == "" {
		return JWTConfig{}, fmt.Errorf("JWT_SECRET wajib diisi di file .env")
	}
	if len(secret) < 32 {
		log.Println("Peringatan: JWT_SECRET kurang dari 32 karakter, disarankan pakai string acak minimal 32 karakter")
	}

	rawExpires := strings.TrimSpace(os.Getenv("JWT_EXPIRES_IN"))
	if rawExpires == "" {
		return JWTConfig{}, fmt.Errorf("JWT_EXPIRES_IN wajib diisi di file .env (contoh: 24h)")
	}

	expiresIn, err := time.ParseDuration(rawExpires)
	if err != nil || expiresIn <= 0 {
		return JWTConfig{}, fmt.Errorf("JWT_EXPIRES_IN tidak valid (%q), gunakan format durasi positif seperti 24h atau 30m", rawExpires)
	}

	return JWTConfig{
		Secret:    []byte(secret),
		ExpiresIn: expiresIn,
	}, nil
}