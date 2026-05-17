# API 调试示例

下面命令用于快速验证后端。

## 健康检查

```bash
curl http://127.0.0.1:3000/api/health
```

## 创建房间

```bash
curl -X POST http://127.0.0.1:3000/api/rooms \
  -H "Content-Type: application/json" \
  -d '{
    "clientId": "host-local-001",
    "displayName": "Host"
  }'
```

## 加入房间

把 `ROOM_CODE` 替换成创建接口返回值：

```bash
curl -X POST http://127.0.0.1:3000/api/rooms/join \
  -H "Content-Type: application/json" \
  -d '{
    "roomCode": "ROOM_CODE",
    "clientId": "guest-local-001",
    "displayName": "Guest"
  }'
```

## 离开房间

```bash
curl -X POST http://127.0.0.1:3000/api/rooms/leave \
  -H "Content-Type: application/json" \
  -d '{
    "roomCode": "ROOM_CODE",
    "clientId": "guest-local-001"
  }'
```

## 关闭房间

必须传房主的 `clientId`：

```bash
curl -X POST http://127.0.0.1:3000/api/rooms/close \
  -H "Content-Type: application/json" \
  -d '{
    "roomCode": "ROOM_CODE",
    "clientId": "host-local-001"
  }'
```

## 调试建议

- 先把创建接口返回的 `roomCode` 抄下来
- 先验证加入成功，再验证满房与不存在房间
- 最后验证最后一个参与者离开时是否自动清理房间
