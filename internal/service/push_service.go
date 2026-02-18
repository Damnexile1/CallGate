package service

import (
	"context"
	"log"

	"callgate/internal/config"
)

// PushService отвечает за отправку push-уведомлений
// В MVP можно оставить заглушкой, подключить позже
type PushService struct {
	cfg    *config.Config
	enabled bool
}

func NewPushService(cfg *config.Config) *PushService {
	enabled := cfg.FCMKey != "" || (cfg.APNsKeyID != "" && cfg.APNsTeamID != "")
	return &PushService{
		cfg:     cfg,
		enabled: enabled,
	}
}

// SendCallNotification отправляет push о входящем звонке
func (s *PushService) SendCallNotification(ctx context.Context, userID, callID, callerName string) error {
	if !s.enabled {
		log.Printf("[PUSH] disabled, would send to %s: call %s from %s", userID, callID, callerName)
		return nil
	}

	// TODO: реализовать отправку через FCM/APNs
	// FCM: https://fcm.googleapis.com/fcm/send
	// APNs: https://api.push.apple.com/3/device/<device-token>

	log.Printf("[PUSH] sending to %s: call %s from %s", userID, callID, callerName)
	return nil
}
