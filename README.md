# Yuyin

一个“无登录、房间码进房、语音优先”的极简桌面语音软件骨架。

当前仓库不是成品，而是一个可继续开发的单仓库脚手架，目标是把以下三块一次性定型：

- `desktop-app`：本地桌面客户端，推荐 `Tauri 2 + Svelte + TypeScript`
- `server`：极小业务后端，推荐 `Go + Fiber`
- `deploy`：媒体与部署模板，推荐 `LiveKit + coturn + Docker Compose`

## 目标产品形态

- 用户无需注册登录
- 房主点击“创建房间”后拿到一个短房间码
- 其他人输入房间码后立即进入
- 以语音聊天为核心，文本聊天与房内状态是后续可选能力

## 为什么不是“纯本地无服务器”

这个产品表面上可以“无登录”，但不能完全“无服务端”。

原因很简单：

- `WebRTC` 建链需要 `signaling`
- 跨 NAT 和防火墙通常需要 `STUN/TURN`
- 多人语音如果不用 `SFU`，网络和音频稳定性会明显变差

所以这里采用的工程方案是：

- 客户端尽量轻
- 业务后端尽量薄
- 媒体层交给专门的实时音视频服务

## 目录

```text
yuyin/
  ARCHITECTURE.md
  ROADMAP.md
  README.md
  docs/
  shared/
  desktop-app/
  server/
  deploy/
```

## 推荐落地顺序

1. 先把 `server` 的房间创建、加入、离开接口补齐并跑通
2. 再把 `desktop-app` 的创建房间、加入房间、设备配置、本地设置补齐
3. 然后接 `LiveKit token` 签发与客户端入房
4. 最后做部署与网络穿透

## 当前状态

这个仓库已经包含：

- 完整的架构文档
- 客户端目录结构和关键文件
- 服务端目录结构和关键文件
- 部署模板文件
- 给后续协作模型使用的接力说明

这个仓库还没有做：

- 真实可用的 LiveKit token 签发联调
- 完整 UI 与状态管理
- 自动化测试
- 一键部署验证

## 你接下来怎么用

你可以让 DeepSeek 按以下顺序接力：

1. 读 `ARCHITECTURE.md`
2. 读 `docs/IMPLEMENTATION_GUIDE.md`
3. 读 `docs/DEEPSEEK_TASKS.md`
4. 如需直接喂提示词，使用 `docs/DEEPSEEK_PROMPT.md`
5. 联调时参考 `docs/LOCAL_DEV.md` 与 `docs/API_CURL_EXAMPLES.md`
6. 先补 `server`
7. 再补 `desktop-app`
8. 最后补 `deploy`

## 本机环境说明

我当前这个会话里检测到：

- `Node.js` 已安装
- `npm` 已安装
- `Go` 未安装到当前 Linux 侧 PATH
- `Rust/Cargo` 未安装到当前 Linux 侧 PATH

所以这次我先把骨架和实现说明写完整，没有在当前环境里实际跑构建。
