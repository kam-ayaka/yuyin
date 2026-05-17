import {
  Room,
  RoomEvent,
  ConnectionState,
  type RoomOptions,
  type RemoteParticipant,
  type LocalParticipant,
} from 'livekit-client';

let activeRoom: Room | null = null;

export interface ParticipantSnapshot {
  identity: string;
  displayName: string;
  isLocal: boolean;
  isSpeaking: boolean;
  audioLevel: number;
  isMicrophoneEnabled: boolean;
}

export interface ConnectVoiceRoomOptions {
  wsUrl: string;
  token: string;
  autoEnableMic: boolean;
  onStateChange?: (message: string) => void;
  onParticipantsChange?: (participants: ParticipantSnapshot[]) => void;
  onConnectionStateChange?: (state: string) => void;
}

export function getActiveRoom(): Room | null {
  return activeRoom;
}

export function getConnectionState(): string {
  if (!activeRoom) {
    return 'disconnected';
  }
  return activeRoom.state.toString();
}

export function getLocalParticipant(): LocalParticipant | undefined {
  return activeRoom?.localParticipant;
}

export async function connectVoiceRoom(
  options: ConnectVoiceRoomOptions,
): Promise<Room> {
  if (!options.token || options.token.startsWith('DEV_ONLY_')) {
    throw new Error(
      '当前 token 为 stub，占位模式下不会真的连接语音房间。请先补齐服务端 LiveKit token 签发。',
    );
  }

  if (activeRoom) {
    await activeRoom.disconnect();
    activeRoom = null;
  }

  const roomOptions: RoomOptions = {
    adaptiveStream: true,
    dynacast: true,
  };

  const room = new Room(roomOptions);
  options.onStateChange?.('正在准备连接...');

  function emitParticipants() {
    if (!activeRoom) return;

    const snapshots: ParticipantSnapshot[] = [];

    const local = activeRoom.localParticipant;
    snapshots.push({
      identity: local.identity,
      displayName: local.name ?? local.identity,
      isLocal: true,
      isSpeaking: local.isSpeaking,
      audioLevel: local.audioLevel,
      isMicrophoneEnabled: local.isMicrophoneEnabled,
    });

    for (const [, p] of activeRoom.remoteParticipants) {
      snapshots.push({
        identity: p.identity,
        displayName: p.name ?? p.identity,
        isLocal: false,
        isSpeaking: p.isSpeaking,
        audioLevel: p.audioLevel,
        isMicrophoneEnabled: p.isMicrophoneEnabled,
      });
    }

    options.onParticipantsChange?.(snapshots);
  }

  room.on(RoomEvent.Connected, () => {
    options.onStateChange?.('语音连接成功。');
    options.onConnectionStateChange?.(ConnectionState.Connected);
    emitParticipants();
  });

  room.on(RoomEvent.Disconnected, () => {
    options.onStateChange?.('语音连接已断开。');
    options.onConnectionStateChange?.(ConnectionState.Disconnected);
  });

  room.on(RoomEvent.Reconnecting, () => {
    options.onStateChange?.('正在重新连接...');
    options.onConnectionStateChange?.(ConnectionState.Reconnecting);
  });

  room.on(RoomEvent.Reconnected, () => {
    options.onStateChange?.('已重新连接。');
    options.onConnectionStateChange?.(ConnectionState.Connected);
  });

  room.on(RoomEvent.ParticipantConnected, (participant) => {
    options.onStateChange?.(`成员加入：${participant.name ?? participant.identity}`);
    emitParticipants();
  });

  room.on(RoomEvent.ParticipantDisconnected, (participant) => {
    options.onStateChange?.(`成员离开：${participant.name ?? participant.identity}`);
    emitParticipants();
  });

  room.on(RoomEvent.TrackSubscribed, () => {
    emitParticipants();
  });

  room.on(RoomEvent.TrackUnsubscribed, () => {
    emitParticipants();
  });

  room.on(RoomEvent.ActiveSpeakersChanged, () => {
    emitParticipants();
  });

  await room.connect(options.wsUrl, options.token);

  if (options.autoEnableMic) {
    try {
      await room.localParticipant.setMicrophoneEnabled(true);
    } catch {
      options.onStateChange?.('麦克风权限被拒绝，当前以静音模式加入。');
    }
  }

  activeRoom = room;
  emitParticipants();
  return room;
}

export async function toggleMicrophone(): Promise<boolean> {
  if (!activeRoom) {
    return false;
  }

  const currentState = activeRoom.localParticipant.isMicrophoneEnabled;
  await activeRoom.localParticipant.setMicrophoneEnabled(!currentState);
  return !currentState;
}

export async function disconnectVoiceRoom(): Promise<void> {
  if (!activeRoom) {
    return;
  }

  await activeRoom.disconnect();
  activeRoom = null;
}
