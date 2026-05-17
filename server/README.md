# Server

这个目录负责“无登录房间系统”的最小业务后端。

## 只做什么

- 创建房间码
- 加入房间
- 离开房间
- 关闭房间
- 签发 LiveKit token

## 不做什么

- 不做账号系统
- 不做数据库
- 不做复杂权限

## 接力开发优先级

1. `internal/service/room_service.go`
2. `internal/livekit/token.go`
3. `internal/http/handlers/room.go`
4. 测试文件

## 最小启动目标

- 启动 API
- 通过 curl 创建房间
- 通过 curl 加入房间
- 通过 curl 离开房间
