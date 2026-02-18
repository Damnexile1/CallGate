package turn

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"callgate/internal/config"
	"time"
)

// Service предоставляет методы для работы с coturn
type Service struct {
	cfg *config.Config
}

func NewService(cfg *config.Config) *Service {
	return &Service{cfg: cfg}
}

// GenerateCredentials генерирует временные credentials для coturn
// Используется механизм long-term credentials (RFC 5389)
func (s *Service) GenerateCredentials(username string) (string, string, error) {
	// Формируем TTL для credentials
	ttl := int64(s.cfg.TURNTTL.Seconds())
	timestamp := time.Now().Unix() + ttl

	// Формат username для coturn: timestamp:username
	turnUsername := fmt.Sprintf("%d:%s", timestamp, username)

	// Password = HMAC-SHA1(timestamp:username, secret)
	h := hmac.New(sha1.New, []byte(s.cfg.TURNPassword))
	h.Write([]byte(turnUsername))
	password := base64.StdEncoding.EncodeToString(h.Sum(nil))

	return turnUsername, password, nil
}

// GetTURNCredentials возвращает полные данные для подключения к TURN
func (s *Service) GetTURNCredentials(userID string) (map[string]interface{}, error) {
	username, password, err := s.GenerateCredentials(userID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"urls":       []string{s.cfg.TURNServerURL},
		"username":   username,
		"credential": password,
	}, nil
}
