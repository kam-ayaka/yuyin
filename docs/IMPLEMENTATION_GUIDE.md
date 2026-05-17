# 实现指南

这份文档给继续开发的人用，目标不是介绍架构，而是告诉他“从哪里开始写、先写到什么程度算完成”。

## 推荐顺序

1. 先补 `server`
2. 再补 `desktop-app`
3. 最后补 `deploy`

原因：

- 客户端创建和加入房间都依赖后端接口
- 语音接入依赖后端 token 签发
- 部署文件必须以最终代码的环境变量为准

## 服务端文件级说明

### `server/cmd/api/main.go`

职责：

- 组装配置、store、token provider、service、router

继续开发建议：

- 保持这里是纯装配层，不写业务逻辑
- 后续如果加日志、优雅退出、定时清理，都从这里挂

### `server/internal/config/config.go`

职责：

- 读取环境变量

继续开发建议：

- 可以补一个 `Validate()` 方法
- 对 `ROOM_CODE_LENGTH`、`ROOM_MAX_PARTICIPANTS` 做最小值保护
- 对 `LIVEKIT_WS_URL` 做空值保护

### `server/internal/models/room.go`

职责：

- 定义请求、响应、房间、参与者模型

继续开发建议：

- 如果后面加房内成员列表接口，优先复用这里的 `Participant`
- 第一版不要把模型拆得过细

### `server/internal/code/generator.go`

职责：

- 生成房间码
- 生成参与者 identity

继续开发建议：

- 保证房间码只用不易混淆字符
- 测试里要断言不会出现 `0 O 1 I`

### `server/internal/service/room_service.go`

职责：

- 处理创建、加入、离开、关闭房间的核心业务

继续开发建议：

- 这里是后端最核心文件，优先写测试
- 不要把 HTTP 相关逻辑写进 service
- 如果要做房间 TTL 清理，也应由 service 暴露方法，不要塞到 handler

建议后续补的能力：

- `ListParticipants(roomCode string)`
- `CleanupExpiredRooms()`
- 重复加入时刷新昵称和 token

### `server/internal/livekit/token.go`

职责：

- 根据业务层请求签发 LiveKit token

继续开发建议：

- 当前文件仍是“可运行骨架”，真实联调时必须确认使用的 LiveKit Go 包 API 与版本一致
- 如果 `SetName` 或 grant 结构与依赖版本不一致，以官方包文档为准修正
- `ALLOW_FAKE_TOKENS` 只保留在开发环境

### `server/internal/http/handlers/room.go`

职责：

- 请求解析
- 调 service
- 统一错误返回

继续开发建议：

- 后面如需扩展，优先把错误写入独立 `errors.go`
- 当前阶段不要引入复杂 validator 框架，手写校验足够

## 客户端文件级说明

### `desktop-app/src/App.svelte`

职责：

- 管理页面主状态
- 协调创建房间、加入房间、离开房间

继续开发建议：

- 现在是单文件状态管理，MVP 合理
- 如果房内 UI 增多，再把房内状态拆到 store
- 保持“首页即入口”，不要先做多页面路由

建议补的内容：

- 房内成员列表
- 麦克风开关
- 麦克风权限失败提示
- 加入房间中的 loading 状态禁用按钮

### `desktop-app/src/lib/api.ts`

职责：

- 统一请求 API

继续开发建议：

- 保持错误结构统一
- 如果后面加 `closeRoom`，也放在这里
- 不要把重试逻辑写得太重

### `desktop-app/src/lib/livekit.ts`

职责：

- 统一封装 LiveKit 连接和断开

继续开发建议：

- 这个文件后面应该继续扩成一个“小适配层”
- 不要让 `App.svelte` 直接处理太多 SDK 事件

建议补的能力：

- 输出房内成员快照
- 暴露本地麦克风开关方法
- 暴露当前连接状态
- 处理 `Reconnecting` / `Reconnected`

### `desktop-app/src/lib/tauri.ts`

职责：

- 封装 Tauri invoke

继续开发建议：

- 不要在界面里直接写 `invoke`
- 如果后面增加设备测试、日志目录、配置目录，都放这里统一调

### `desktop-app/src-tauri/src/lib.rs`

职责：

- 本地配置读写
- 生成 `clientId`

继续开发建议：

- 当前已经够做 MVP
- 后续最多补“设置文件损坏自动恢复”
- 不要把网络逻辑写到 Rust 侧

## 部署文件说明

### `deploy/docker-compose.yml`

继续开发建议：

- 当前是模板
- 真实部署时请拆出 `.env`
- 不要把密钥硬编码进 compose

### `deploy/livekit.yaml`

继续开发建议：

- 用真实 key 替换示例 key
- 核对 `rtc` 端口和公网出口

### `deploy/coturn/turnserver.conf`

继续开发建议：

- 正式环境一定要替换 `static-auth-secret`
- 根据公网 IP 或域名配置 `external-ip`

## 每阶段完成后的自检

### 服务端完成后

- 能本地启动
- `GET /api/health` 返回正常
- Postman 或 curl 可创建/加入/离开房间

### 客户端完成后

- 能创建房间
- 能加入房间
- stub 模式提示合理
- 真实 token 模式可入房

### 部署完成后

- 环境变量说明完整
- 端口和域名替换步骤完整
- 文档里区分开发环境与生产环境
