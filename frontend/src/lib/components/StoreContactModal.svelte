<script>
  import { apiRequest } from '../api.js';

  let { store = null, user = null, onClose, onNotify } = $props();

  let messages = $state([]);
  let text = $state('');
  let sending = $state(false);

  $effect(() => {
    if (store && user) {
      loadMessages(store.id);
    } else {
      messages = [];
    }
  });

  async function loadMessages(storeId) {
    try {
      const res = await apiRequest(`/api/stores/${storeId}/messages`);
      messages = res.messages || [];
    } catch {
      messages = [];
    }
  }

  async function sendMessage(e) {
    e.preventDefault();
    if (!store || !text.trim()) return;
    if (!user) {
      onNotify?.("Do'kon bilan bog'lanish uchun Profil orqali kiring.");
      return;
    }
    sending = true;
    try {
      await apiRequest(`/api/stores/${store.id}/contact`, {
        method: 'POST',
        body: JSON.stringify({ message: text })
      });
      text = '';
      await loadMessages(store.id);
      onNotify?.("Do'konga xabar yuborildi!");
    } catch (err) {
      onNotify?.(err.message);
    } finally {
      sending = false;
    }
  }
</script>

{#if store}
  <div class="modal-backdrop" role="presentation" onclick={onClose}>
    <div
      class="modal-card"
      role="dialog"
      aria-modal="true"
      tabindex="-1"
      onclick={(e) => e.stopPropagation()}
      onkeydown={(e) => e.key === 'Escape' && onClose?.()}
    >
      <div class="modal-header">
        <h3>🏪 {store.name}</h3>
        <button class="btn btn-outline btn-sm" onclick={onClose}>Yopish</button>
      </div>

      <div class="panel" style="background: var(--sky-tint); font-size: 0.86rem;">
        <div><strong>Manzil:</strong> {store.address} ({store.distance_km} km)</div>
        <div><strong>Ish vaqti:</strong> {store.working_hours}</div>
        <div><strong>Telefon:</strong> {store.phone} · ⭐ {store.rating}</div>
      </div>

      <form onsubmit={sendMessage} style="display: flex; gap: 8px; margin-bottom: 14px;">
        <input
          type="text"
          bind:value={text}
          placeholder="Do'konga savol yozing (masalan: olib ketish mumkinmi?)..."
          style="flex: 1; border: 1px solid var(--border); border-radius: 12px; padding: 10px 12px;"
        />
        <button class="btn btn-primary" type="submit" disabled={sending}>
          {sending ? '...' : 'Yuborish'}
        </button>
      </form>

      {#if messages.length > 0}
        <div style="display: flex; flex-direction: column; gap: 8px; max-height: 240px; overflow-y: auto;">
          {#each messages as m}
            <div style="background: var(--bg); padding: 10px 12px; border-radius: 14px; font-size: 0.84rem;">
              <div><strong>{m.user_name}:</strong> {m.message}</div>
              {#if m.reply}
                <div style="margin-top: 6px; color: var(--navy); background: var(--white); padding: 7px 10px; border-radius: 10px;">
                  {m.reply}
                </div>
              {/if}
            </div>
          {/each}
        </div>
      {/if}
    </div>
  </div>
{/if}
