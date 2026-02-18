package service

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"callgate/internal/models"
)

var (
	ErrCallNotFound      = errors.New("call not found")
	ErrCallAlreadyExists = errors.New("call already exists")
	ErrCallEnded         = errors.New("call already ended")
	ErrBusy              = errors.New("user is busy")
)

// CallManager управляет сессиями звонков в памяти
// В продакшене лучше использовать Redis для shared state
type CallManager struct {
	mu       sync.RWMutex
	sessions map[string]*models.CallSession
	userCalls map[string]string // userID -> callID (для проверки занятости)
}

func NewCallManager() *CallManager {
	return &CallManager{
		sessions:  make(map[string]*models.CallSession),
		userCalls: make(map[string]string),
	}
}

// CreateCall создаёт новую сессию звонка
func (m *CallManager) CreateCall(callerID, calleeID string) (*models.CallSession, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Проверяем, не занят ли кто-то из участников
	if _, exists := m.userCalls[callerID]; exists {
		return nil, ErrBusy
	}
	if _, exists := m.userCalls[calleeID]; exists {
		return nil, ErrBusy
	}

	now := time.Now().Unix()
	callID := generateCallID(callerID, calleeID, now)

	session := &models.CallSession{
		ID:         callID,
		CallerID:   callerID,
		CalleeID:   calleeID,
		Status:     models.StatusInitiated,
		CreatedAt:  now,
		CallerICEs: make([]models.ICECandidate, 0),
		CalleeICEs: make([]models.ICECandidate, 0),
	}

	m.sessions[callID] = session
	m.userCalls[callerID] = callID
	m.userCalls[calleeID] = callID

	return session, nil
}

// GetCall возвращает сессию по ID
func (m *CallManager) GetCall(callID string) (*models.CallSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	session, exists := m.sessions[callID]
	if !exists {
		return nil, ErrCallNotFound
	}
	return session, nil
}

// GetCallByUser возвращает активный звонок пользователя
func (m *CallManager) GetCallByUser(userID string) (*models.CallSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	callID, exists := m.userCalls[userID]
	if !exists {
		return nil, ErrCallNotFound
	}

	session, ok := m.sessions[callID]
	if !ok {
		return nil, ErrCallNotFound
	}
	return session, nil
}

// AcceptCall принимает звонок
func (m *CallManager) AcceptCall(callID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, exists := m.sessions[callID]
	if !exists {
		return ErrCallNotFound
	}

	if session.Status == models.StatusEnded {
		return ErrCallEnded
	}

	now := time.Now().Unix()
	session.Status = models.StatusAccepted
	session.AcceptedAt = &now

	return nil
}

// DeclineCall отклоняет звонок
func (m *CallManager) DeclineCall(callID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, exists := m.sessions[callID]
	if !exists {
		return ErrCallNotFound
	}

	session.Status = models.StatusEnded
	now := time.Now().Unix()
	session.EndedAt = &now

	// Освобождаем участников
	delete(m.userCalls, session.CallerID)
	delete(m.userCalls, session.CalleeID)

	return nil
}

// EndCall завершает звонок
func (m *CallManager) EndCall(callID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, exists := m.sessions[callID]
	if !exists {
		return ErrCallNotFound
	}

	session.Status = models.StatusEnded
	now := time.Now().Unix()
	session.EndedAt = &now

	// Освобождаем участников
	delete(m.userCalls, session.CallerID)
	delete(m.userCalls, session.CalleeID)

	return nil
}

// AddICECandidate добавляет ICE кандидата
func (m *CallManager) AddICECandidate(callID string, candidate models.ICECandidate, fromCaller bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, exists := m.sessions[callID]
	if !exists {
		return ErrCallNotFound
	}

	if fromCaller {
		session.CallerICEs = append(session.CallerICEs, candidate)
	} else {
		session.CalleeICEs = append(session.CalleeICEs, candidate)
	}

	return nil
}

// SetSDP устанавливает SDP для участника
func (m *CallManager) SetSDP(callID string, sdp *models.SDP, fromCaller bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, exists := m.sessions[callID]
	if !exists {
		return ErrCallNotFound
	}

	if fromCaller {
		session.CallerSDP = sdp
	} else {
		session.CalleeSDP = sdp
	}

	return nil
}

// GetOtherParty возвращает ID второго участника звонка
func (m *CallManager) GetOtherParty(callID string, userID string) (string, error) {
	session, err := m.GetCall(callID)
	if err != nil {
		return "", err
	}

	if session.CallerID == userID {
		return session.CalleeID, nil
	}
	return session.CallerID, nil
}

// generateCallID создаёт уникальный ID для звонка
func generateCallID(userID1, userID2 string, timestamp int64) string {
	// Простой детерминированный ID (в продакшене лучше UUID)
	return fmt.Sprintf("call_%d_%s_%s", timestamp, userID1, userID2)
}
