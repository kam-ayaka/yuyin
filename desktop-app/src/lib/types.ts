export interface LocalSettings {
  clientId: string;
  displayName: string;
  lastRoomCode: string;
  preferredInputDeviceId: string;
  autoConnectMic: boolean;
}

export interface ParticipantInfo {
  clientId: string;
  identity: string;
  displayName: string;
  isHost: boolean;
  joinedAt: string;
}

export interface CreateRoomRequest {
  clientId: string;
  displayName: string;
}

export interface JoinRoomRequest {
  roomCode: string;
  clientId: string;
  displayName: string;
}

export interface LeaveRoomRequest {
  roomCode: string;
  clientId: string;
}

export interface JoinRoomResponse {
  roomCode: string;
  roomName: string;
  wsUrl: string;
  token: string;
  tokenMode: 'real' | 'stub';
  expiresAt?: string;
  participant: ParticipantInfo;
  participantCount?: number;
}

export interface CloseRoomRequest {
  roomCode: string;
  clientId: string;
}

export interface RoomSession {
  roomCode: string;
  roomName: string;
  tokenMode: 'real' | 'stub';
  participantCount: number;
  isHost: boolean;
  participants: ParticipantInfo[];
  isMicOn: boolean;
  isConnected: boolean;
  connectionState: string;
}
