# 给 DeepSeek 的接力任务

这份文档不是泛泛的待办，而是按“先后顺序 + 文件定位 + 验收结果”写好的接力清单。

执行前先读：

1. `ARCHITECTURE.md`
2. `docs/API.md`
3. `docs/CLIENT_FLOW.md`
4. `docs/IMPLEMENTATION_GUIDE.md`

## 全局约束

- 不要改产品方向：仍然是“无登录、房间码进房、多人语音优先”
- 不要把服务端做重：第一版仍然是内存房间存储
- 不要新增数据库
- 不要把 `LiveKit API secret` 放到客户端
- 不要把客户端改成 Electron
- 先做能跑通的 MVP，再做视觉和扩展

## 阶段 1：补齐服务端主流程

目标：

- `POST /api/rooms`
- `POST /api/rooms/join`
- `POST /api/rooms/leave`
- `POST /api/rooms/close`
- `GET /api/health`

主要文件：

- `server/cmd/api/main.go`
- `server/internal/http/router.go`
- `server/internal/http/handlers/room.go`
- `server/internal/service/room_service.go`
- `server/internal/store/memory/room_store.go`
- `server/internal/models/room.go`

必须完成的事：

- 校验请求参数
- 统一错误响应
- 房间码大写化
- 房间人数限制
- 房间空时自动删除
- 房主关闭房间时校验 `hostClientId`

验收标准：

- 创建房间返回 `201`
- 加入不存在房间返回 `404 ROOM_NOT_FOUND`
- 房间满返回 `409 ROOM_FULL`
- 非房主关闭房间返回 `403 FORBIDDEN`
- 最后一个人离开房间后，房间从内存中消失

## 阶段 2：补齐 LiveKit token 真实签发

目标：

- 从当前 `stub` 模式切到真实 `JWT`
- 用真实 token 让客户端可进语音房间

主要文件：

- `server/internal/livekit/token.go`
- `server/.env.example`
- `deploy/livekit.yaml`

必须完成的事：

- 读取 `LIVEKIT_API_KEY`
- 读取 `LIVEKIT_API_SECRET`
- 为 host 和 guest 都签发 join token
- token 至少要包含：
  - `room`
  - `identity`
  - `roomJoin`
  - `canPublish`
  - `canSubscribe`
- 把 `displayName` 尽量同步给 participant name

验收标准：

- `ALLOW_FAKE_TOKENS=false` 时，没有 key/secret 应直接报错
- `ALLOW_FAKE_TOKENS=true` 时，仍允许本地假 token 调试
- 客户端拿到真实 token 后，可以实际连接 `LiveKit`

## 阶段 3：补齐客户端语音接入

目标：

- 点击创建房间后进入语音房
- 点击加入房间后进入语音房
- 自动启用麦克风
- 房内显示成员信息

主要文件：

- `desktop-app/src/App.svelte`
- `desktop-app/src/lib/api.ts`
- `desktop-app/src/lib/livekit.ts`
- `desktop-app/src/lib/types.ts`

必须完成的事：

- 对创建房间和加入房间状态做清晰反馈
- 连接失败时提示明确错误
- 监听 `ParticipantConnected / ParticipantDisconnected`
- 给前端留出成员列表状态
- 不做视频，只做音频

验收标准：

- 成功入房后能看到房间码和房内状态
- 断开连接后状态恢复
- stub token 模式不应该抛浏览器级红屏，而应该显示业务提示

## 阶段 4：补齐本地设置

目标：

- 保留昵称
- 保留上次房间码
- 保留麦克风偏好

主要文件：

- `desktop-app/src/lib/tauri.ts`
- `desktop-app/src-tauri/src/lib.rs`

必须完成的事：

- 本地首次启动自动生成 `clientId`
- 设置文件损坏时回退默认值
- 前端刷新或重开后仍能读到设置

验收标准：

- 重启客户端后昵称仍在
- 上次输入的房间码仍可显示
- 设置文件不存在时不报错

## 阶段 5：补齐测试

目标：

- 给后端核心逻辑加单元测试

主要文件：

- `server/internal/service/room_service_test.go`
- `server/internal/code/generator_test.go`

必须覆盖：

- 创建房间
- 加入房间
- 加入不存在房间
- 房间满
- 最后一个参与者离开后自动清理
- 非房主关闭房间
- 房主关闭房间
- 房间码长度与字符集

## 阶段 6：补齐部署模板

目标：

- 让这套项目具备“按配置部署”的基础

主要文件：

- `deploy/docker-compose.yml`
- `deploy/livekit.yaml`
- `deploy/coturn/turnserver.conf`
- `docs/DEPLOYMENT.md`

必须完成的事：

- 梳理开发环境和生产环境配置差异
- 写明正式域名、TLS、TURN 外网地址要如何替换
- 标明哪些端口必须放通

## 不要做的事

- 不要自行引入数据库
- 不要上复杂状态库
- 不要先做群聊文字消息
- 不要先做视频通话
- 不要把代码结构大改成另一套框架

## 接力结束时应提交的结果

- 所有服务端接口能本地启动
- 客户端能跑起来
- 如果有真实 LiveKit 配置，客户端可以实际入房
- 测试文件已创建并至少覆盖核心路径
