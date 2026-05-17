# 验收清单

## 服务端

- `GET /api/health` 返回 200
- `POST /api/rooms` 返回房间码、roomName、wsUrl、token、participant
- `POST /api/rooms/join` 成功时返回 participantCount
- `POST /api/rooms/join` 对不存在房间返回 `ROOM_NOT_FOUND`
- `POST /api/rooms/join` 对满房返回 `ROOM_FULL`
- `POST /api/rooms/leave` 成功返回 `{ "ok": true }`
- 非房主关闭房间返回 `FORBIDDEN`
- 房间空了以后自动删除

## 客户端

- 首次启动自动生成 `clientId`
- 能记住昵称
- 能记住上次房间码
- 创建房间后状态正确切换
- 加入房间后状态正确切换
- stub token 模式给出友好提示
- real token 模式下能连接语音
- 离开房间后 UI 恢复到可重新进入状态

## 部署

- API、LiveKit、coturn 均有示例配置
- 文档写明开发环境使用方式
- 文档写明生产环境需要替换的变量

## 测试

- 有 `room_service` 单元测试
- 有 `generator` 单元测试
- 至少覆盖核心成功路径和失败路径
