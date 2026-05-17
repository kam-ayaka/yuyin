<script lang="ts">
  import { onMount } from 'svelte';
  import CreateRoomCard from './components/CreateRoomCard.svelte';
  import JoinRoomCard from './components/JoinRoomCard.svelte';
  import { createRoom, joinRoom, leaveRoom, closeRoom } from './lib/api';
  import {
    connectVoiceRoom,
    disconnectVoiceRoom,
    toggleMicrophone,
    getConnectionState,
    type ParticipantSnapshot,
  } from './lib/livekit';
  import {
    loadLocalSettings,
    saveLocalSettings,
    getOrCreateClientId,
  } from './lib/tauri';
  import type {
    JoinRoomResponse,
    LocalSettings,
    RoomSession,
    ParticipantInfo,
  } from './lib/types';

  let settings: LocalSettings = {
    clientId: '',
    displayName: '',
    lastRoomCode: '',
    preferredInputDeviceId: '',
    autoConnectMic: true,
  };

  let appPhase:
    | 'idle'
    | 'creating-room'
    | 'joining-room'
    | 'connecting-voice'
    | 'in-room'
    | 'error' = 'idle';

  let statusMessage = '等待创建或加入房间。';
  let activeSession: RoomSession | null = null;
  let participants: ParticipantInfo[] = [];
  let isLeaving = false;
  let isClosing = false;

  onMount(async () => {
    try {
      const clientId = await getOrCreateClientId();
      const stored = await loadLocalSettings();
      settings = {
        ...settings,
        ...stored,
        clientId,
      };
    } catch (error) {
      console.error(error);
      statusMessage = '本地配置加载失败，当前使用默认设置。';
    }
  });

  async function persistSettings() {
    await saveLocalSettings(settings);
  }

  async function ensureClientId() {
    if (!settings.clientId) {
      settings.clientId = await getOrCreateClientId();
    }
  }

  function mapResponseToSession(response: JoinRoomResponse): RoomSession {
    return {
      roomCode: response.roomCode,
      roomName: response.roomName,
      tokenMode: response.tokenMode,
      participantCount: response.participantCount ?? 1,
      isHost: response.participant.isHost,
      participants: [response.participant],
      isMicOn: false,
      isConnected: false,
      connectionState: 'idle',
    };
  }

  async function handleCreateRoom(displayName: string) {
    appPhase = 'creating-room';
    statusMessage = '正在创建房间...';

    try {
      await ensureClientId();
      settings.displayName = displayName;
      await persistSettings();

      const response = await createRoom({
        clientId: settings.clientId,
        displayName,
      });

      settings.lastRoomCode = response.roomCode;
      await persistSettings();

      activeSession = mapResponseToSession(response);
      await connectIfPossible(response);
    } catch (error) {
      appPhase = 'error';
      statusMessage = formatError(error);
    }
  }

  async function handleJoinRoom(displayName: string, roomCode: string) {
    appPhase = 'joining-room';
    statusMessage = '正在加入房间...';

    try {
      await ensureClientId();
      settings.displayName = displayName;
      settings.lastRoomCode = roomCode.toUpperCase();
      await persistSettings();

      const response = await joinRoom({
        clientId: settings.clientId,
        displayName,
        roomCode,
      });

      activeSession = mapResponseToSession(response);
      await connectIfPossible(response);
    } catch (error) {
      appPhase = 'error';
      statusMessage = formatError(error);
    }
  }

  async function handleLeaveRoom() {
    if (!activeSession) return;

    isLeaving = true;
    try {
      await disconnectVoiceRoom();
      await leaveRoom({
        roomCode: activeSession.roomCode,
        clientId: settings.clientId,
      });
    } catch (error) {
      console.error(error);
    } finally {
      isLeaving = false;
      activeSession = null;
      participants = [];
      appPhase = 'idle';
      statusMessage = '已离开房间。';
    }
  }

  async function handleCloseRoom() {
    if (!activeSession) return;

    isClosing = true;
    try {
      await disconnectVoiceRoom();
      await closeRoom({
        roomCode: activeSession.roomCode,
        clientId: settings.clientId,
      });
    } catch (error) {
      statusMessage = formatError(error);
    } finally {
      isClosing = false;
      activeSession = null;
      participants = [];
      appPhase = 'idle';
      statusMessage = '房间已关闭。';
    }
  }

  async function handleToggleMic() {
    try {
      const enabled = await toggleMicrophone();
      if (activeSession) {
        activeSession.isMicOn = enabled;
        activeSession = activeSession;
      }
    } catch {
      statusMessage = '无法切换麦克风状态。';
    }
  }

  async function connectIfPossible(response: JoinRoomResponse) {
    if (response.tokenMode !== 'real') {
      appPhase = 'idle';
      statusMessage =
        '后端当前处于 stub token 模式，房间逻辑已创建，但尚未真正接入 LiveKit。请补齐服务端 LiveKit token 配置。';
      return;
    }

    appPhase = 'connecting-voice';
    statusMessage = '正在连接语音房间...';

    await connectVoiceRoom({
      wsUrl: response.wsUrl,
      token: response.token,
      autoEnableMic: settings.autoConnectMic,
      onStateChange: (message) => {
        statusMessage = message;
      },
      onParticipantsChange: (snapshots: ParticipantSnapshot[]) => {
        participants = snapshots.map((s) => ({
          clientId: s.identity,
          identity: s.identity,
          displayName: s.displayName,
          isHost: false,
          joinedAt: '',
        }));

        if (activeSession) {
          activeSession.participantCount = snapshots.length;
          activeSession.isMicOn = snapshots.some(
            (s) => s.isLocal && s.isMicrophoneEnabled,
          );
          activeSession.isConnected = true;
          activeSession.connectionState = getConnectionState();
          activeSession = { ...activeSession };
        }
      },
      onConnectionStateChange: (state) => {
        if (activeSession) {
          activeSession.connectionState = state;
          activeSession = { ...activeSession };
        }
      },
    });

    appPhase = 'in-room';
    statusMessage = `已进入房间 ${response.roomCode}。`;
  }

  function formatError(error: unknown): string {
    if (error instanceof Error) {
      return error.message;
    }
    return '发生未知错误。';
  }

  $: isLoading = appPhase === 'creating-room' || appPhase === 'joining-room' || appPhase === 'connecting-voice';
  $: showRoom = !!activeSession || appPhase === 'in-room';
</script>

<div class="shell">
  <section class="hero">
    <div class="eyebrow">Yuyin Desktop MVP</div>
    <h1>房间码进房的极简语音软件</h1>
    <p>
      无需注册登录，输入昵称即可创建或加入语音房间。当前界面已为多人语音场景做好准备。
    </p>
  </section>

  {#if !showRoom}
    <section class="grid">
      <CreateRoomCard
        initialDisplayName={settings.displayName}
        disabled={isLoading}
        onCreate={handleCreateRoom}
      />

      <JoinRoomCard
        initialDisplayName={settings.displayName}
        initialRoomCode={settings.lastRoomCode}
        disabled={isLoading}
        onJoin={handleJoinRoom}
      />
    </section>
  {/if}

  {#if activeSession}
    <section class="panel room-panel">
      <div class="room-header">
        <div>
          <h3>当前房间</h3>
          <div class="room-code">{activeSession.roomCode}</div>
        </div>
        <div class="room-badges">
          {#if activeSession.isConnected}
            <span class="badge badge-connected">已连接</span>
          {:else if activeSession.connectionState === 'reconnecting'}
            <span class="badge badge-reconnecting">重连中</span>
          {:else}
            <span class="badge badge-disconnected">未连接</span>
          {/if}
        </div>
      </div>

      <div class="meta">
        <div class="chip">角色：{activeSession.isHost ? '房主' : '成员'}</div>
        <div class="chip">参与人数：{participants.length || activeSession.participantCount}</div>
        <div class="chip">Token 模式：{activeSession.tokenMode}</div>
      </div>

      {#if participants.length > 0}
        <div class="member-list">
          <h4>房间成员</h4>
          {#each participants as p}
            <div class="member-row">
              <span class="member-name">{p.displayName}</span>
              <span class="member-id">{p.identity}</span>
            </div>
          {/each}
        </div>
      {/if}

      <div class="room-actions">
        {#if activeSession.isConnected}
          <button
            class={activeSession.isMicOn ? 'primary' : 'ghost'}
            on:click={handleToggleMic}
          >
            {activeSession.isMicOn ? '关闭麦克风' : '开启麦克风'}
          </button>
        {/if}
        <button class="ghost" on:click={handleLeaveRoom} disabled={isLeaving}>
          {isLeaving ? '正在离开...' : '离开房间'}
        </button>
        {#if activeSession.isHost}
          <button class="ghost danger" on:click={handleCloseRoom} disabled={isClosing}>
            {isClosing ? '正在关闭...' : '关闭房间'}
          </button>
        {/if}
      </div>
    </section>
  {/if}

  <section class="status">
    <strong>状态：</strong>{statusMessage}
  </section>

  <div class="footer-note">
    当前前端文件已补全本地设置、API 调用、LiveKit 连接、成员列表和麦克风控制。
  </div>
</div>

<style>
  .room-panel {
    margin-top: 18px;
  }

  .room-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    flex-wrap: wrap;
    gap: 10px;
  }

  .room-header h3 {
    margin: 0 0 6px 0;
  }

  .room-code {
    font-size: 2rem;
    letter-spacing: 0.12em;
    font-weight: 800;
  }

  .room-badges {
    display: flex;
    gap: 8px;
  }

  .badge {
    padding: 4px 10px;
    border-radius: 8px;
    font-size: 0.8rem;
    font-weight: 600;
  }

  .badge-connected {
    background: rgba(40, 185, 146, 0.18);
    color: #28b992;
  }

  .badge-reconnecting {
    background: rgba(255, 180, 40, 0.18);
    color: #ffb428;
  }

  .badge-disconnected {
    background: rgba(255, 255, 255, 0.06);
    color: #8391a1;
  }

  .room-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    margin-top: 16px;
  }

  .room-actions button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .danger {
    background: rgba(255, 77, 77, 0.12);
    color: #ff6b6b;
  }

  .danger:hover {
    background: rgba(255, 77, 77, 0.2);
  }

  .member-list {
    margin-top: 16px;
    padding-top: 16px;
    border-top: 1px solid rgba(255, 255, 255, 0.06);
  }

  .member-list h4 {
    margin: 0 0 10px 0;
    font-size: 0.9rem;
    color: #8391a1;
    text-transform: uppercase;
    letter-spacing: 0.06em;
  }

  .member-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 8px 10px;
    border-radius: 10px;
    background: rgba(255, 255, 255, 0.03);
    margin-bottom: 4px;
  }

  .member-name {
    font-weight: 500;
    color: #e8edf2;
  }

  .member-id {
    font-size: 0.8rem;
    color: #7f91a7;
    font-family: monospace;
  }
</style>
