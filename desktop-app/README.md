# Desktop App

这个目录是桌面端 MVP。

## 当前目标

- 首页完成创建房间与加入房间
- 通过后端获取 token
- 连接 LiveKit 音频房间
- 保存本地设置

## 当前不做

- 视频
- 多页面路由
- 重型状态管理库

## 接力开发优先级

1. `src/App.svelte`
2. `src/lib/livekit.ts`
3. `src/lib/api.ts`
4. `src-tauri/src/lib.rs`

## 开发时的关键约束

- 前端不保存 `LiveKit API secret`
- 本地只保留轻量设置
- 房内状态优先简单可读
