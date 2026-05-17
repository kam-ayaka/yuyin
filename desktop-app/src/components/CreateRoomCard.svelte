<script lang="ts">
  export let initialDisplayName = '';
  export let disabled = false;
  export let onCreate: (displayName: string) => Promise<void>;

  let displayName = initialDisplayName;

  $: if (initialDisplayName && !displayName) {
    displayName = initialDisplayName;
  }

  $: canSubmit = displayName.trim().length > 0 && !disabled;

  async function submit() {
    const value = displayName.trim();
    if (!value || disabled) {
      return;
    }

    await onCreate(value);
  }
</script>

<section class="panel">
  <h2>创建房间</h2>
  <p>房主不需要注册。输入昵称后，立即生成短房间码。</p>

  <div class="form">
    <input
      bind:value={displayName}
      maxlength="24"
      placeholder="输入你的昵称"
      disabled={disabled}
    />
    <button class="primary" on:click={submit} disabled={!canSubmit}>
      {disabled ? '创建中...' : '创建房间'}
    </button>
  </div>
</section>
