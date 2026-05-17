# 部署说明

## 组件

- `api`：业务后端
- `livekit`：实时媒体服务器
- `coturn`：TURN 服务
- `redis`：如果后面扩到多节点或需要共享状态可启用
- `caddy`：可选的反向代理与 TLS 终结

## 开发环境

开发阶段允许：

- HTTP API
- 明文 `ws://` 连接
- `ALLOW_FAKE_TOKENS=true`

## 生产环境

生产必须：

- 用 `https://` 和 `wss://`
- 关闭 `ALLOW_FAKE_TOKENS`
- 配好 `LIVEKIT_API_KEY` 与 `LIVEKIT_API_SECRET`
- 配好 `TURN` 外网地址

## 端口建议

- `3000`：业务 API
- `7880`：LiveKit 信令
- `7881`：LiveKit RTC/TCP fallback
- `50000-50100/udp`：RTC UDP
- `3478`：TURN

## 部署建议

第一版建议用一台独立 Linux VPS。

最小规格：

- 2 vCPU
- 4 GB RAM
- 稳定公网带宽

如果房间人数和并发增加，再拆分媒体层与 API 层。
