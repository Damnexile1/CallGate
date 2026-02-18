package models

import "github.com/golang-jwt/jwt/v5"

// CallStatus представляет статус звонка
type CallStatus string

const (
	StatusInitiated CallStatus = "initiated"
	StatusRinging   CallStatus = "ringing"
	StatusAccepted  CallStatus = "accepted"
	StatusEnded     CallStatus = "ended"
	StatusBusy      CallStatus = "busy"
	StatusTimeout   CallStatus = "timeout"
	StatusFailed    CallStatus = "failed"
)

// MessageType определяет тип signaling-сообщения
type MessageType string

const (
	MsgOffer        MessageType = "offer"
	MsgAnswer       MessageType = "answer"
	MsgICECandidate MessageType = "ice_candidate"
	MsgCallStart    MessageType = "call_start"
	MsgCallAccept   MessageType = "call_accept"
	MsgCallDecline  MessageType = "call_decline"
	MsgCallEnd      MessageType = "call_end"
	MsgError        MessageType = "error"
)

// SDP описывает сессионное описание WebRTC
type SDP struct {
	Type string `json:"type"` // offer, answer, pranswer, rollback
	SDP  string `json:"sdp"`
}

// ICECandidate представляет ICE-кандидата
type ICECandidate struct {
	Candidate string `json:"candidate"`
	SdpMid    string `json:"sdpMid"`
	SdpMLine  int    `json:"sdpMLineIndex"`
}

// SignalingMessage — базовое сообщение между клиентами через signaling-сервер
type SignalingMessage struct {
	Type       MessageType   `json:"type"`
	CallID     string        `json:"callId"`
	From       string        `json:"from"`       // ID инициатора
	To         string        `json:"to"`         // ID получателя
	SDP        *SDP          `json:"sdp,omitempty"`
	Candidate  *ICECandidate `json:"candidate,omitempty"`
	Timestamp  int64         `json:"timestamp"`
}

// CallSession представляет активную сессию звонка
type CallSession struct {
	ID           string     `json:"id"`
	CallerID     string     `json:"callerId"`
	CalleeID     string     `json:"calleeId"`
	Status       CallStatus `json:"status"`
	CreatedAt    int64      `json:"createdAt"`
	AcceptedAt   *int64     `json:"acceptedAt,omitempty"`
	EndedAt      *int64     `json:"endedAt,omitempty"`
	CallerSDP    *SDP       `json:"-"` // не передаём клиентам
	CalleeSDP    *SDP       `json:"-"`
	CallerICEs   []ICECandidate `json:"-"`
	CalleeICEs   []ICECandidate `json:"-"`
}

// ErrorResponse — ответ при ошибке
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Details string `json:"details,omitempty"`
}

// AuthClaims представляет JWT claims для аутентификации
type AuthClaims struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	TenantID string `json:"tenantId,omitempty"`
	jwt.RegisteredClaims
}
