use serde::{Deserialize, Serialize};
use std::fs;
use std::path::PathBuf;
use thiserror::Error;
use uuid::Uuid;

// 这个文件只负责本地轻量配置与 clientId。
// DeepSeek 接力时不要把网络请求或语音逻辑搬到 Rust 侧。

#[derive(Debug, Serialize, Deserialize, Clone)]
#[serde(rename_all = "camelCase")]
struct LocalSettings {
    client_id: String,
    display_name: String,
    last_room_code: String,
    preferred_input_device_id: String,
    auto_connect_mic: bool,
}

impl Default for LocalSettings {
    fn default() -> Self {
        Self {
            client_id: String::new(),
            display_name: String::new(),
            last_room_code: String::new(),
            preferred_input_device_id: String::new(),
            auto_connect_mic: true,
        }
    }
}

#[derive(Debug, Error)]
enum SettingsError {
    #[error("config directory not found")]
    ConfigDirMissing,
    #[error("io error: {0}")]
    Io(#[from] std::io::Error),
    #[error("json error: {0}")]
    Json(#[from] serde_json::Error),
}

fn app_dir() -> Result<PathBuf, SettingsError> {
    let mut dir = dirs::config_dir().ok_or(SettingsError::ConfigDirMissing)?;
    dir.push("Yuyin");
    Ok(dir)
}

fn settings_file() -> Result<PathBuf, SettingsError> {
    let mut path = app_dir()?;
    path.push("settings.json");
    Ok(path)
}

fn ensure_parent_dir() -> Result<(), SettingsError> {
    let dir = app_dir()?;
    fs::create_dir_all(dir)?;
    Ok(())
}

fn load_settings_internal() -> Result<LocalSettings, SettingsError> {
    let path = settings_file()?;

    if !path.exists() {
      return Ok(LocalSettings::default());
    }

    let content = fs::read_to_string(path)?;
    let settings = serde_json::from_str::<LocalSettings>(&content)?;
    Ok(settings)
}

fn save_settings_internal(settings: &LocalSettings) -> Result<(), SettingsError> {
    ensure_parent_dir()?;
    let path = settings_file()?;
    let content = serde_json::to_string_pretty(settings)?;
    fs::write(path, content)?;
    Ok(())
}

#[tauri::command]
fn get_or_create_client_id() -> Result<String, String> {
    let mut settings = load_settings_internal().unwrap_or_default();

    if settings.client_id.trim().is_empty() {
        settings.client_id = Uuid::new_v4().to_string();
        save_settings_internal(&settings).map_err(|error| error.to_string())?;
    }

    Ok(settings.client_id)
}

#[tauri::command]
fn load_local_settings() -> Result<LocalSettings, String> {
    load_settings_internal().map_err(|error| error.to_string())
}

#[tauri::command]
fn save_local_settings(settings: LocalSettings) -> Result<(), String> {
    save_settings_internal(&settings).map_err(|error| error.to_string())
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .invoke_handler(tauri::generate_handler![
            get_or_create_client_id,
            load_local_settings,
            save_local_settings
        ])
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
