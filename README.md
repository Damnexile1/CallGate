# CallGate

Микросервис для P2P звонков 1-на-1 на базе WebRTC.

## Архитектура

```
┌─────────────┐     WebSocket      ┌─────────────┐
│   Client A  │ ◄────────────────► │  CallGate   │
│ (Web/iOS/Android)│  Signaling     │  Server     │
└─────────────┘                    └─────────────┘
       │                                 │
       │         ┌─────────────┐         │
       └────────►│   coturn    │◄────────┘
                 │  STUN/TURN  │
                 └─────────────┘
       ▲
       │ WebRTC P2P
       │
┌─────────────┐
│   Client B  │
│ (Web/iOS/Android)│
└─────────────┘
```

## Компоненты

- **Signaling Server (Go)** — WebSocket сервер для обмена SDP/ICE между клиентами
- **coturn** — STUN/TURN сервер для прохождения NAT
- **JWT Auth** — аутентификация клиентов
- **Push Service** — уведомления о входящих звонках (FCM/APNs)

## Быстрый старт

### Через Docker Compose

```bash
docker-compose up --build
```

Сервис будет доступен на `http://localhost:8080`

### Локальная разработка

```bash
# Установить зависимости
go mod download

# Запустить сервер
go run ./cmd/server
```

## Конфигурация

Переменные окружения:

| Переменная | Описание | По умолчанию |
|------------|----------|--------------|
| `HOST` | Хост сервера | `0.0.0.0` |
| `PORT` | Порт сервера | `8080` |
| `JWT_SECRET` | Секрет JWT токенов | `change-me-in-production` |
| `JWT_EXPIRATION` | Время жизни токена (сек) | `86400` |
| `TURN_SERVER_URL` | URL TURN сервера | `turn:localhost:3478` |
| `TURN_USERNAME` | Пользователь TURN | `callgate` |
| `TURN_PASSWORD` | Пароль TURN | `callgate-secret` |
| `TURN_REALM` | Realm TURN | `callgate` |
| `TURN_TTL` | TTL credentials (сек) | `86400` |
| `FCM_KEY` | Firebase API ключ | - |
| `APNS_KEY_ID` | Apple Key ID | - |
| `APNS_TEAM_ID` | Apple Team ID | - |
| `LOG_LEVEL` | Уровень логирования | `info` |

## API

### Аутентификация

```http
POST /api/token
Content-Type: application/json

{
  "userId": "user123",
  "username": "John Doe",
  "tenantId": "tenant456"
}

Response:
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6..."
}
```

### WebSocket подключение

```
ws://localhost:8080/ws?token=<JWT_TOKEN>
```

### Сообщения

#### Инициировать звонок
```json
{
  "type": "call_start",
  "callId": "call_123_user1_user2",
  "to": "user2",
  "sdp": { "type": "offer", "sdp": "v=0..." }
}
```

#### Принять звонок
```json
{
  "type": "call_accept",
  "callId": "call_123_user1_user2",
  "sdp": { "type": "answer", "sdp": "v=0..." }
}
```

#### Отклонить звонок
```json
{
  "type": "call_decline",
  "callId": "call_123_user1_user2"
}
```

#### Завершить звонок
```json
{
  "type": "call_end",
  "callId": "call_123_user1_user2"
}
```

#### ICE кандидат
```json
{
  "type": "ice_candidate",
  "callId": "call_123_user1_user2",
  "candidate": {
    "candidate": "candidate:... typ host",
    "sdpMid": "0",
    "sdpMLineIndex": 0
  }
}
```

### Health check

```http
GET /health

Response: {"status":"ok"}
```

## TURN credentials

Получить временные credentials для TURN:

```http
GET /api/turn/credentials?userId=user123

Response:
{
  "urls": ["turn:localhost:3478"],
  "username": "1708272000:user123",
  "credential": "base64-hmac-sha1..."
}
```

## Интеграция с клиентами

### Web (JavaScript)

```javascript
const token = await getToken(); // получить через POST /api/token
const ws = new WebSocket(`ws://localhost:8080/ws?token=${token}`);

ws.onopen = () => {
  // Инициировать звонок
  ws.send(JSON.stringify({
    type: 'call_start',
    to: 'user2',
    callId: 'call_' + Date.now() + '_user1_user2'
  }));
};
```

### iOS (Swift)

```swift
import WebRTC

let pc = RTCPeerConnection(configuration: config)
// Подключиться к WebSocket и обмениваться SDP/ICE
```

### Android (Kotlin)

```kotlin
import org.webrtc.*

val pc = PeerConnectionFactory.builder()
    .createPeerConnection(rtcConfig, observer)
// Подключиться к WebSocket и обмениваться SDP/ICE
```

## Структура проекта

```
callgate/
├── cmd/
│   └── server/
│       └── main.go          # Точка входа
├── internal/
│   ├── config/
│   │   └── config.go        # Конфигурация
│   ├── models/
│   │   └── models.go        # Модели данных
│   ├── service/
│   │   ├── call_manager.go  # Управление звонками
│   │   └── push_service.go  # Push уведомления
│   └── handler/
│       └── hub.go           # WebSocket обработчик
├── pkg/
│   ├── auth/
│   │   └── auth.go          # JWT аутентификация
│   └── turn/
│       └── turn.go          # TURN credentials
├── docker-compose.yml
├── Dockerfile
├── turnserver.conf
└── README.md
```

## Production чеклист

- [ ] Сменить JWT_SECRET на случайную строку
- [ ] Настроить HTTPS (TLS)
- [ ] Ограничить CORS домены
- [ ] Настроить rate limiting
- [ ] Включить мониторинг (Prometheus/Grafana)
- [ ] Настроить логирование (ELK/Cloud)
- [ ] Развернуть TURN на отдельном сервере с публичным IP
- [ ] Настроить FCM/APNs для push уведомлений
- [ ] Добавить метрики звонков (длительность, успех/неудача)

## Roadmap MVP

1. ✅ Базовый signaling (WebSocket)
2. ✅ JWT аутентификация
3. ✅ TURN интеграция
4. ✅ Call сессии (initiated/ringing/accepted/ended)
5. ⏳ Push уведомления (FCM/APNs)
6. ⏳ Метрики и наблюдаемость
7. ⏳ Реаконнект при обрыве соединения
8. ⏳ История звонков

## Лицензия

MIT
