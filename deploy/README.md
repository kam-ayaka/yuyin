# 部署目录说明

本目录包含生产环境部署所需的配置文件模板。

## 文件说明

| 文件 | 用途 |
|------|------|
| `docker-compose.yml` | 一键启动 api + livekit + coturn |
| `livekit.yaml` | LiveKit 服务端配置 |
| `coturn/turnserver.conf` | Coturn TURN 服务器配置 |
| `.env` | 生产环境变量（需从示例创建） |

## 部署步骤

### 1. 准备环境变量

```bash
cp server/.env.example deploy/.env
```

编辑 `deploy/.env`，填入：
- `LIVEKIT_API_KEY` 和 `LIVEKIT_API_SECRET`（需与 `livekit.yaml` 中 keys 一致）
- `PUBLIC_BASE_URL`（你服务器的域名）
- `LIVEKIT_WS_URL`（WebSocket 地址）
- `ALLOW_FAKE_TOKENS` 设为 `false`

### 2. 配置 LiveKit

编辑 `deploy/livekit.yaml`：
- 将 `devkey: secret` 替换为正式的 key/secret 对
- 根据网络环境配置 `use_external_ip` 和 `node_ip`
- 如需使用独立 coturn，取消注释 `turn_servers` 配置

### 3. 配置 Coturn

编辑 `deploy/coturn/turnserver.conf`：
- 替换 `static-auth-secret` 为强随机字符串
- 替换 `realm` 为你的域名
- 填上服务器公网 IP（`external-ip`）
- 生产环境建议启用 TLS

### 4. 启动服务

```bash
cd deploy
docker compose up -d
```

### 5. 配置防火墙/安全组

公网需要放行以下端口：

| 端口 | 协议 | 用途 |
|------|------|------|
| 80/443 | TCP | Web 服务（如使用 Caddy/Nginx 反向代理） |
| 3000 | TCP | 业务 API |
| 7880 | TCP | LiveKit WebSocket |
| 7881 | TCP | LiveKit RTC TCP |
| 3478 | TCP/UDP | TURN/STUN |
| 50000-50100 | UDP | LiveKit RTC 媒体端口 |

### 6. 反向代理（推荐）

生产环境建议通过 Caddy 或 Nginx 反向代理 API 和 LiveKit WebSocket：

```
# Caddy 示例
voice.your-domain.com {
  reverse_proxy localhost:3000
}
livekit.your-domain.com {
  reverse_proxy localhost:7880
}
```

## 开发环境 vs 生产环境

| 配置项 | 开发环境 | 生产环境 |
|--------|----------|----------|
| LIVEKIT_WS_URL | ws://127.0.0.1:7880 | wss://livekit.your-domain.com |
| PUBLIC_BASE_URL | http://127.0.0.1:3000 | https://voice.your-domain.com |
| ALLOW_FAKE_TOKENS | true | false |
| livekit.yaml keys | devkey: secret | 强随机 key/secret |
| coturn external-ip | 注释掉 | 填公网 IP |
| coturn TLS | 禁用 | 启用 |

## 验证部署

```bash
# 健康检查
curl https://voice.your-domain.com/api/health

# 创建房间
curl -X POST https://voice.your-domain.com/api/rooms \
  -H "Content-Type: application/json" \
  -d '{"clientId": "test-001", "displayName": "Test"}'
```

如果返回包含 `"tokenMode": "real"` 的响应，说明 LiveKit 集成正常。
