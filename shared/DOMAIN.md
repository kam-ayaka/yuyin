# 领域说明

## 核心实体

### Client

本地设备实例，不是账号。

字段：

- `clientId`
- `displayName`

### Room

短生命周期语音房间。

字段：

- `roomCode`
- `roomName`
- `status`
- `hostClientId`
- `participants`
- `expiresAt`

### Participant

房间中的一个设备连接。

字段：

- `clientId`
- `identity`
- `displayName`
- `isHost`
- `joinedAt`

## 非目标

当前版本不设计：

- 好友
- 历史会话持久化
- 消息漫游
- 多端同步
- 用户等级
