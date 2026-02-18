package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"callgate/internal/models"
	"callgate/internal/service"
	"callgate/pkg/auth"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // В продакшене настроить CORS
	},
}

// Client представляет подключённого клиента
type Client struct {
	userID   string
	conn     *websocket.Conn
	hub      *Hub
	mu       sync.Mutex
}

// Hub управляет подключениями клиентов
type Hub struct {
	mu        sync.RWMutex
	clients   map[string]*Client // userID -> Client
	callMgr   *service.CallManager
	pushSvc   *service.PushService
	authSvc   *auth.Service
}

func NewHub(callMgr *service.CallManager, pushSvc *service.PushService, authSvc *auth.Service) *Hub {
	return &Hub{
		clients: make(map[string]*Client),
		callMgr: callMgr,
		pushSvc: pushSvc,
		authSvc: authSvc,
	}
}

// HandleWebSocket обрабатывает WebSocket подключения
func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Проверяем JWT токен
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "missing token", http.StatusUnauthorized)
		return
	}

	claims, err := h.authSvc.ValidateToken(token)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[WS] upgrade error: %v", err)
		return
	}

	client := &Client{
		userID: claims.UserID,
		conn:   conn,
		hub:    h,
	}

	h.registerClient(client)
	defer h.unregisterClient(client)

	// Отправляем TURN credentials при подключении
	turnCreds, err := h.getTurnCredentials(claims.UserID)
	if err == nil {
		client.send(map[string]interface{}{
			"type": "turn_config",
			"config": turnCreds,
		})
	}

	// Читаем сообщения
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("[WS] read error for %s: %v", claims.UserID, err)
			}
			break
		}

		if err := h.handleMessage(client, message); err != nil {
			log.Printf("[WS] handle message error: %v", err)
			client.send(models.ErrorResponse{
				Error: err.Error(),
				Code:  400,
			})
		}
	}
}

func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[client.userID] = client
	log.Printf("[WS] client connected: %s (total: %d)", client.userID, len(h.clients))
}

func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, client.userID)
	client.conn.Close()
	log.Printf("[WS] client disconnected: %s (total: %d)", client.userID, len(h.clients))
}

func (h *Hub) handleMessage(client *Client, data []byte) error {
	var msg models.SignalingMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		log.Printf("[WS] unmarshal error: %v, data: %s", err, string(data))
		return err
	}

	msg.From = client.userID
	log.Printf("[WS] received %s from %s: call %s, data: %s", msg.Type, msg.From, msg.CallID, string(data))

	switch msg.Type {
	case models.MsgCallStart:
		return h.handleCallStart(client, &msg)
	case models.MsgCallAccept:
		return h.handleCallAccept(client, &msg)
	case models.MsgCallDecline:
		return h.handleCallDecline(client, &msg)
	case models.MsgCallEnd:
		return h.handleCallEnd(client, &msg)
	case models.MsgOffer:
		return h.handleOffer(client, &msg)
	case models.MsgAnswer:
		return h.handleAnswer(client, &msg)
	case models.MsgICECandidate:
		return h.handleICECandidate(client, &msg)
	default:
		return nil
	}
}

func (h *Hub) handleCallStart(client *Client, msg *models.SignalingMessage) error {
	session, err := h.callMgr.CreateCall(msg.From, msg.To)
	if err != nil {
		return err
	}

	// Сохраняем SDP offer если есть
	if msg.SDP != nil {
		h.callMgr.SetSDP(session.ID, msg.SDP, true)
	}

	// Отправляем предложение получателю с правильным callId
	recipient := h.getClient(msg.To)
	if recipient != nil {
		log.Printf("[WS] forwarding call_start to %s", msg.To)
		recipient.send(map[string]interface{}{
			"type":   "call_start",
			"callId": session.ID,
			"from":   msg.From,
			"sdp":    msg.SDP,
		})
	} else {
		// Пользователь офлайн — отправляем push
		log.Printf("[WS] user %s offline, sending push", msg.To)
		h.pushSvc.SendCallNotification(nil, msg.To, session.ID, msg.From)
	}

	// Подтверждаем инициатору
	client.send(map[string]interface{}{
		"type":   "call_started",
		"callId": session.ID,
		"status": string(session.Status),
	})

	return nil
}

func (h *Hub) handleCallAccept(client *Client, msg *models.SignalingMessage) error {
	if err := h.callMgr.AcceptCall(msg.CallID); err != nil {
		return err
	}

	// Отправляем SDP answer инициатору
	otherID, _ := h.callMgr.GetOtherParty(msg.CallID, client.userID)
	other := h.getClient(otherID)
	if other != nil {
		other.send(map[string]interface{}{
			"type":   "call_accepted",
			"callId": msg.CallID,
			"sdp":    msg.SDP,
		})
	}

	return nil
}

func (h *Hub) handleCallDecline(client *Client, msg *models.SignalingMessage) error {
	if err := h.callMgr.DeclineCall(msg.CallID); err != nil {
		return err
	}

	// Уведомляем инициатора
	session, _ := h.callMgr.GetCall(msg.CallID)
	other := h.getClient(session.CallerID)
	if other != nil {
		other.send(map[string]interface{}{
			"type":   "call_declined",
			"callId": msg.CallID,
		})
	}

	return nil
}

func (h *Hub) handleCallEnd(client *Client, msg *models.SignalingMessage) error {
	if err := h.callMgr.EndCall(msg.CallID); err != nil {
		return err
	}

	// Уведомляем второго участника
	otherID, _ := h.callMgr.GetOtherParty(msg.CallID, client.userID)
	other := h.getClient(otherID)
	if other != nil {
		other.send(map[string]interface{}{
			"type":   "call_ended",
			"callId": msg.CallID,
		})
	}

	return nil
}

func (h *Hub) handleOffer(client *Client, msg *models.SignalingMessage) error {
	h.callMgr.SetSDP(msg.CallID, msg.SDP, client.userID == h.getCallerID(msg.CallID))

	otherID, _ := h.callMgr.GetOtherParty(msg.CallID, client.userID)
	other := h.getClient(otherID)
	if other != nil {
		other.send(msg)
	}

	return nil
}

func (h *Hub) handleAnswer(client *Client, msg *models.SignalingMessage) error {
	h.callMgr.SetSDP(msg.CallID, msg.SDP, client.userID == h.getCallerID(msg.CallID))

	otherID, _ := h.callMgr.GetOtherParty(msg.CallID, client.userID)
	other := h.getClient(otherID)
	if other != nil {
		other.send(msg)
	}

	return nil
}

func (h *Hub) handleICECandidate(client *Client, msg *models.SignalingMessage) error {
	isCaller := client.userID == h.getCallerID(msg.CallID)
	h.callMgr.AddICECandidate(msg.CallID, *msg.Candidate, isCaller)

	otherID, _ := h.callMgr.GetOtherParty(msg.CallID, client.userID)
	other := h.getClient(otherID)
	if other != nil {
		other.send(msg)
	}

	return nil
}

func (h *Hub) getClient(userID string) *Client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.clients[userID]
}

func (h *Hub) getCallerID(callID string) string {
	session, err := h.callMgr.GetCall(callID)
	if err != nil {
		return ""
	}
	return session.CallerID
}

func (h *Hub) getTurnCredentials(userID string) (map[string]interface{}, error) {
	// Здесь можно интегрировать с coturn service
	// Пока возвращаем заглушку
	return map[string]interface{}{
		"urls":       []string{"turn:localhost:3478"},
		"username":   "guest",
		"credential": "guest",
	}, nil
}

func (c *Client) send(data interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	message, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return c.conn.WriteMessage(websocket.TextMessage, message)
}
