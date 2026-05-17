# 本地联调说明

这份文档的目标是让继续开发的人不需要反推启动方式。

## 目录职责

- `server`：业务 API
- `desktop-app`：桌面端 UI 与本地设置
- `deploy`：LiveKit / coturn 模板

## 推荐联调顺序

1. 先起 `server`
2. 再确认 `LiveKit` 是否有可用地址
3. 最后起 `desktop-app`

## 服务端本地开发

进入：

```bash
cd server
```

建议步骤：

```bash
go mod tidy
go test ./...
go run ./cmd/api
```

默认端口：

- `3000`

如果本机没有 Go：

- 先安装 Go 1.22+

## 客户端本地开发

进入：

```bash
cd desktop-app
```

建议步骤：

```bash
npm install
npm run dev:web
```

如果本机已经装好 Rust / Cargo / Tauri 前置依赖，再运行：

```bash
npm run dev
```

## LiveKit 本地调试

如果只验证 API 结构，可以允许 stub token：

- `ALLOW_FAKE_TOKENS=true`

如果要验证真实语音：

- 启动 `LiveKit`
- 配置真实 `LIVEKIT_API_KEY`
- 配置真实 `LIVEKIT_API_SECRET`
- 把 `ALLOW_FAKE_TOKENS` 改成 `false`

## 常见卡点

### 1. 客户端创建房间成功，但不能真正进语音房

原因：

- 服务端仍在 stub token 模式

### 2. Tauri 启动失败

原因通常是：

- 没装 Rust
- 没装 Cargo
- 没装 Tauri 平台依赖

### 3. 加入房间时报网络错误

优先检查：

- `VITE_API_BASE_URL`
- `LIVEKIT_WS_URL`
- 服务端是否真的已启动

## 联调完成的最低标准

- 能创建房间
- 能加入房间
- 能离开房间
- 若为真实 token 模式，能实际进音频房
