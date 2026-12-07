<script>
  import { apiRequest, formatUZS } from '../api.js';

  let { productId = null, user = null, onClose, onAddToCart, onNotify } = $props();

  let detail = $state(null);
  let reviews = $state([]);
  let loading = $state(false);

  let rating = $state(5);
  let comment = $state('');

  let showComplaint = $state(false);
  let complaintSubject = $state('');
  let complaintDesc = $state('');

  $effect(() => {
    if (productId) {
      loadDetail(productId);
    } else {
      detail = null;
      reviews = [];
    }
  });

  async function loadDetail(id) {
    loading = true;
    try {
      const res = await apiRequest(`/api/products/${id}`);
      detail = res.product;
      reviews = res.reviews || [];
    } catch (e) {
      onNotify?.(e.message);
    } finally {
      loading = false;
    }
  }

  async function submitReview(e) {
    e.preventDefault();
    if (!detail || !comment.trim()) return;
    try {
      await apiRequest(`/api/products/${detail.id}/reviews`, {
        method: 'POST',
        body: JSON.stringify({ rating: Number(rating), comment })
      });
      comment = '';
      onNotify?.('Bahoyingiz saqlandi!');
      await loadDetail(detail.id);
    } catch (err) {
      onNotify?.(err.message);
    }
  }

  async function submitComplaint(e) {
    e.preventDefault();
    if (!detail || !complaintSubject.trim()) return;
    try {
      await apiRequest('/api/complaints', {
        method: 'POST',
        body: JSON.stringify({
          product_id: detail.id,
          subject: complaintSubject,
          description: complaintDesc
        })
      });
      complaintSubject = '';
      complaintDesc = '';
      showComplaint = false;
      onNotify?.('Shikoyat Nazoratchiga yuborildi.');
    } catch (err) {
      onNotify?.(err.message);
    }
  }
</script>

{#if productId}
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
        <h3>Mahsulot ma'lumotlari</h3>
        <button class="btn btn-outline btn-sm" onclick={onClose}>Yopish</button>
      </div>

      {#if loading}
        <p>Yuklanmoqda...</p>
      {:else if detail}
        <div class="product-thumb" style="height: 130px; margin-bottom: 12px;">
          <span>{detail.image_emoji}</span>
          <span class="quality-badge {detail.quality_status === 'tasdiqlangan' ? 'verified' : ''}">
            Sifat: {detail.quality_score}% ({detail.quality_status})
          </span>
        </div>

        <h2 style="margin: 0 0 6px; color: var(--navy); font-size: 1.2rem;">{detail.title}</h2>
        <div style="font-size: 0.82rem; color: var(--muted); margin-bottom: 10px;">
          🏪 {detail.store_name || 'Mahalliy do\'kon'} · ⭐ {detail.rating} ({detail.review_count} baho) · 🛡️ {detail.warranty_months} oy kafolat
        </div>
        <p style="margin: 0 0 12px; font-size: 0.92rem; line-height: 1.5;">{detail.description}</p>

        {#if detail.inspector_note}
          <div class="panel" style="background: var(--sky-tint); padding: 10px 12px; font-size: 0.82rem;">
            <strong>Nazoratchi izohi:</strong> {detail.inspector_note}
          </div>
        {/if}

        <div style="display: flex; justify-content: space-between; align-items: center; margin: 14px 0;">
          <div style="font-size: 1.25rem; font-weight: 800; color: var(--navy);">
            {formatUZS(detail.price)}
          </div>
          <div style="display: flex; gap: 8px;">
            {#if user?.role === 'xaridor'}
              <button class="btn btn-outline btn-sm" onclick={() => (showComplaint = !showComplaint)}>
                🚩 Shikoyat
              </button>
            {/if}
            <button class="btn btn-primary" onclick={() => { onAddToCart?.(detail); onClose(); }}>
              🛒 Savatga qo'shish
            </button>
          </div>
        </div>

        {#if showComplaint}
          <form class="panel" onsubmit={submitComplaint}>
            <div class="field">
              <label for="comp-subj">Shikoyat mavzusi</label>
              <input id="comp-subj" bind:value={complaintSubject} placeholder="Masalan: Sifat mos kelmadi" required />
            </div>
            <div class="field">
              <label for="comp-desc">Tavsif</label>
              <textarea id="comp-desc" rows="2" bind:value={complaintDesc} placeholder="Batafsil izoh..."></textarea>
            </div>
            <button class="btn btn-danger btn-sm" type="submit">Nazoratchiga yuborish</button>
          </form>
        {/if}

        <hr style="border: none; border-top: 1px solid var(--border); margin: 16px 0;" />
        <h4 style="margin: 0 0 10px; color: var(--navy);">Xaridorlar baholari</h4>

        {#if user?.role === 'xaridor'}
          <form onsubmit={submitReview} style="display: flex; flex-direction: column; gap: 8px; margin-bottom: 14px;">
            <div style="display: flex; gap: 8px; align-items: center;">
              <select bind:value={rating} style="border: 1px solid var(--border); border-radius: 10px; padding: 6px 10px;">
                <option value={5}>⭐⭐⭐⭐⭐ (5)</option>
                <option value={4}>⭐⭐⭐⭐ (4)</option>
                <option value={3}>⭐⭐⭐ (3)</option>
                <option value={2}>⭐⭐ (2)</option>
                <option value={1}>⭐ (1)</option>
              </select>
              <input
                type="text"
                bind:value={comment}
                placeholder="Fikringizni yozing..."
                style="flex: 1; border: 1px solid var(--border); border-radius: 10px; padding: 7px 10px;"
              />
              <button class="btn btn-sky btn-sm" type="submit">Baho qoldirish</button>
            </div>
          </form>
        {/if}

        {#if reviews.length === 0}
          <p style="font-size: 0.84rem; color: var(--muted);">Hali sharhlar yo'q.</p>
        {:else}
          <div style="display: flex; flex-direction: column; gap: 8px;">
            {#each reviews as rev}
              <div style="background: var(--bg); padding: 10px 12px; border-radius: 12px;">
                <div style="display: flex; justify-content: space-between; font-size: 0.8rem; font-weight: 700;">
                  <span>{rev.buyer_name}</span>
                  <span>{'⭐'.repeat(rev.rating)}</span>
                </div>
                <p style="margin: 4px 0 0; font-size: 0.84rem;">{rev.comment}</p>
              </div>
            {/each}
          </div>
        {/if}
      {/if}
    </div>
  </div>
{/if}
