<script lang="ts">
  export let initialDisplayName = '';
  export let initialRoomCode = '';
  export let disabled = false;
  export let onJoin: (displayName: string, roomCode: string) => Promise<void>;

  let displayName = initialDisplayName;
  let roomCode = initialRoomCode;

  $: if (initialDisplayName && !displayName) {
    displayName = initialDisplayName;
  }

  $: if (initialRoomCode && !roomCode) {
    roomCode = initialRoomCode;
  }

  $: canSubmit = displayName.trim().length > 0 && roomCode.trim().length > 0 && !disabled;

  async function submit() {
    const name = displayName.trim();
    const code = roomCode.trim().toUpperCase();

    if (!name || !code || disabled) {
      return;
    }

    await onJoin(name, code);
  }
</script>

<section class="panel">
  <h2>加入房间</h2>
  <p>输入昵称和房间码。房间码统一大写显示与存储。</p>

  <div class="form">
    <input
      bind:value={displayName}
      maxlength="24"
      placeholder="输入你的昵称"
      disabled={disabled}
    />
    <input
      bind:value={roomCode}
      maxlength="8"
      placeholder="输入房间码"
      style="text-transform: uppercase;"
      disabled={disabled}
    />
    <button class="primary" on:click={submit} disabled={!canSubmit}>
      {disabled ? '加入中...' : '加入房间'}
    </button>
  </div>
</section>
