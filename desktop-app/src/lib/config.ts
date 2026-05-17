export const appConfig = {
  apiBaseUrl: import.meta.env.VITE_API_BASE_URL || 'http://127.0.0.1:3000',
  livekitWsUrl: import.meta.env.VITE_LIVEKIT_WS_URL || 'ws://127.0.0.1:7880',
};
