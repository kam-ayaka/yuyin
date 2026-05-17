# API 设计

基础前缀：`/api`

## 1. 健康检查

### `GET /api/health`

响应：

```json
{
  "status": "ok",
  "service": "yuyin-api"
}
```

## 2. 创建房间

### `POST /api/rooms`

请求：

```json
{
  "clientId": "9f0c4c77-9d11-4a5b-ae37-f4bc6fd22c80",
  "displayName": "Ayaka"
}
```

响应：

```json
{
  "roomCode": "7K4M9P",
  "roomName": "room_7K4M9P",
  "wsUrl": "wss://voice.example.com",
  "token": "jwt-or-stub-token",
  "tokenMode": "real",
  "expiresAt": "2026-05-16T08:30:00Z",
  "participant": {
    "clientId": "9f0c4c77-9d11-4a5b-ae37-f4bc6fd22c80",
    "identity": "host_abc123",
    "displayName": "Ayaka",
    "isHost": true,
    "joinedAt": "2026-05-16T08:00:00Z"
  }
}
```

## 3. 加入房间

### `POST /api/rooms/join`

请求：

```json
{
  "roomCode": "7K4M9P",
  "clientId": "c4ef8b91-8ef8-4208-a77d-171943a5d8f3",
  "displayName": "Guest"
}
```

响应：

```json
{
  "roomCode": "7K4M9P",
  "roomName": "room_7K4M9P",
  "wsUrl": "wss://voice.example.com",
  "token": "jwt-or-stub-token",
  "tokenMode": "real",
  "participant": {
    "clientId": "c4ef8b91-8ef8-4208-a77d-171943a5d8f3",
    "identity": "guest_u1f29x",
    "displayName": "Guest",
    "isHost": false,
    "joinedAt": "2026-05-16T08:01:00Z"
  },
  "participantCount": 2
}
```

## 4. 离开房间

### `POST /api/rooms/leave`

请求：

```json
{
  "roomCode": "7K4M9P",
  "clientId": "c4ef8b91-8ef8-4208-a77d-171943a5d8f3"
}
```

响应：

```json
{
  "ok": true
}
```

## 5. 房主关闭房间

### `POST /api/rooms/close`

请求：

```json
{
  "roomCode": "7K4M9P",
  "clientId": "9f0c4c77-9d11-4a5b-ae37-f4bc6fd22c80"
}
```

响应：

```json
{
  "ok": true
}
```

## 错误响应

统一格式建议：

```json
{
  "error": {
    "code": "ROOM_NOT_FOUND",
    "message": "room does not exist"
  }
}
```
