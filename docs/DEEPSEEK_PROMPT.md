# 可直接发给 DeepSeek 的提示词

下面这段可以直接给 DeepSeek。你也可以按实际进度删改。

```text
你现在接手一个名为 yuyin 的项目，目录已经建好，架构已经定了，不要重构成别的方案。

项目目标：
- 无登录
- 房主创建房间后得到房间码
- 其他人输入房间码即可加入
- 以多人语音为核心
- 桌面端尽量轻

技术栈已经固定：
- desktop-app: Tauri 2 + Svelte + TypeScript
- server: Go + Fiber
- realtime: LiveKit + coturn

你开始前先读这些文件：
1. ARCHITECTURE.md
2. docs/API.md
3. docs/CLIENT_FLOW.md
4. docs/IMPLEMENTATION_GUIDE.md
5. docs/DEEPSEEK_TASKS.md

执行要求：
- 不要改技术栈
- 不要引入数据库
- 不要改成 Electron
- 不要先做视频
- 不要先做文字群聊
- 先补服务端，再补客户端，再补部署

服务端目标：
- 跑通创建房间、加入房间、离开房间、关闭房间
- 保持内存房间存储
- 错误码统一
- 有单元测试

客户端目标：
- 首页可创建房间和加入房间
- 成功后能接入 LiveKit 音频房间
- 自动开麦
- 有明确状态提示
- 能显示房内成员

部署目标：
- 补齐 docker-compose、livekit.yaml、turnserver.conf
- 写清楚开发环境和生产环境差异

写代码时请优先在这些文件上继续：
- server/internal/service/room_service.go
- server/internal/livekit/token.go
- server/internal/http/handlers/room.go
- desktop-app/src/App.svelte
- desktop-app/src/lib/livekit.ts
- desktop-app/src/lib/api.ts
- desktop-app/src-tauri/src/lib.rs

完成每一部分后，请说明：
- 改了哪些文件
- 为什么这么改
- 还剩哪些未完成项
```
