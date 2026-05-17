import { invoke } from '@tauri-apps/api/core';
import type { LocalSettings } from './types';

// 这个文件专门做前端到 Tauri command 的薄封装。
// 后续如果加“读取日志目录”或“设备测试结果持久化”，也继续放这里统一调度。

function defaultSettings(): LocalSettings {
  return {
    clientId: '',
    displayName: '',
    lastRoomCode: '',
    preferredInputDeviceId: '',
    autoConnectMic: true,
  };
}

export async function getOrCreateClientId(): Promise<string> {
  try {
    return await invoke<string>('get_or_create_client_id');
  } catch {
    return crypto.randomUUID();
  }
}

export async function loadLocalSettings(): Promise<LocalSettings> {
  try {
    return await invoke<LocalSettings>('load_local_settings');
  } catch {
    return defaultSettings();
  }
}

export async function saveLocalSettings(
  settings: LocalSettings,
): Promise<void> {
  try {
    await invoke('save_local_settings', { settings });
  } catch (error) {
    console.error('failed to save local settings', error);
  }
}
