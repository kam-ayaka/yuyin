import { appConfig } from './config';
import type {
  CreateRoomRequest,
  JoinRoomRequest,
  JoinRoomResponse,
  LeaveRoomRequest,
  CloseRoomRequest,
} from './types';

async function request<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const response = await fetch(`${appConfig.apiBaseUrl}${path}`, {
    headers: {
      'Content-Type': 'application/json',
      ...(options.headers ?? {}),
    },
    ...options,
  });

  if (!response.ok) {
    let message = `request failed with status ${response.status}`;

    try {
      const payload = await response.json();
      message = payload?.error?.message ?? message;
    } catch {
      // ignore response parse failure
    }

    throw new Error(message);
  }

  return (await response.json()) as T;
}

export async function createRoom(
  payload: CreateRoomRequest,
): Promise<JoinRoomResponse> {
  return request<JoinRoomResponse>('/api/rooms', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function joinRoom(
  payload: JoinRoomRequest,
): Promise<JoinRoomResponse> {
  return request<JoinRoomResponse>('/api/rooms/join', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function leaveRoom(payload: LeaveRoomRequest): Promise<void> {
  await request<{ ok: boolean }>('/api/rooms/leave', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function closeRoom(payload: CloseRoomRequest): Promise<void> {
  await request<{ ok: boolean }>('/api/rooms/close', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}
