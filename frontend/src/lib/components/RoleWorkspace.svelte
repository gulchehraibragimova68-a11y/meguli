<script>
  import { apiRequest, formatUZS, roleLabel } from '../api.js';

  let { user, onNotify, onRefreshCatalog } = $props();

  let analytics = $state(null);
  let sellerProducts = $state([]);
  let roleOrders = $state([]);
  let inspectorData = $state({ products: [], complaints: [] });
  let supportTickets = $state([]);
  let adminData = $state({ users: [], fraud_alerts: [], stats: {} });

  // Seller create product form
  let newTitle = $state('');
  let newCategory = $state('Elektronika');
  let newPrice = $state('');
  let newStock = $state(10);
  let newWarranty = $state(12);
  let newDesc = $state('');
  let newTags = $state('');
  let newEmoji = $state('📦');

  // Support reply draft
  let ticketReplies = $state({});
  let complaintResolutions = $state({});

  $effect(() => {
    if (user) {
      loadRoleData();
    }
  });

  async function loadRoleData() {
    try {
      analytics = await apiRequest('/api/analytics');
    } catch {
      analytics = null;
    }

    if (user.role === 'sotuvchi') {
      try {
        const [pRes, oRes] = await Promise.all([
          apiRequest('/api/products?mine=1'),
          apiRequest('/api/orders')
        ]);
        sellerProducts = pRes.products || [];
        roleOrders = oRes.orders || [];
      } catch (e) {
        onNotify?.(e.message);
      }
    } else if (user.role === 'yetkazib_beruvchi') {
      try {
        const oRes = await apiRequest('/api/orders');
        roleOrders = oRes.orders || [];
      } catch (e) {
        onNotify?.(e.message);
      }
    } else if (user.role === 'nazoratchi') {
      try {
        inspectorData = await apiRequest('/api/inspector/dashboard');
      } catch (e) {
        onNotify?.(e.message);
      }
    } else if (user.role === 'texnik_yordam' || user.role === 'xaridor') {
      try {
        const tRes = await apiRequest('/api/support/tickets');
        supportTickets = tRes.tickets || [];
      } catch {
        supportTickets = [];
      }
    }

    if (user.role === 'administrator') {
      try {
        adminData = await apiRequest('/api/admin/dashboard');
      } catch (e) {
        onNotify?.(e.message);
      }
    }
  }

  async function createProduct(e) {
    e.preventDefault();
    try {
      const res = await apiRequest('/api/products', {
        method: 'POST',
        body: JSON.stringify({
          title: newTitle,
          category: newCategory,
          price: Number(newPrice),
          stock: Number(newStock),
          warranty_months: Number(newWarranty),
          description: newDesc,
          tags: newTags,
          image_emoji: newEmoji
        })
      });
      newTitle = '';
      newPrice = '';
      newDesc = '';
      newTags = '';
      onNotify?.(
        res.fraud_flagged
          ? "Mahsulot qo'shildi, lekin anti-fraud tekshiruviga tushdi!"
          : "Mahsulot muvaffaqiyatli joylashtirildi!"
      );
      await loadRoleData();
      onRefreshCatalog?.();
    } catch (err) {
      onNotify?.(err.message);
    }
  }

  async function updatePrice(prod) {
    const val = prompt(`"${prod.title}" uchun yangi narx (so'm):`, String(prod.price));
    if (!val) return;
    try {
      await apiRequest(`/api/products/${prod.id}`, {
        method: 'PUT',
        body: JSON.stringify({ price: Number(val) })
      });
      onNotify?.('Narx yangilandi!');
      await loadRoleData();
      onRefreshCatalog?.();
    } catch (err) {
      onNotify?.(err.message);
    }
  }

  async function changeOrderStatus(orderId, status) {
    try {
      await apiRequest(`/api/orders/${orderId}/status`, {
        method: 'PATCH',
        body: JSON.stringify({ status })
      });
      onNotify?.(`Buyurtma #${orderId} holati: ${status}`);
      await loadRoleData();
    } catch (err) {
      onNotify?.(err.message);
    }
  }

  async function verifyProduct(pid, status, score) {
    try {
      await apiRequest(`/api/inspector/products/${pid}/verify`, {
        method: 'POST',
        body: JSON.stringify({
          quality_status: status,
          quality_score: score,
          inspector_note: status === 'tasdiqlangan' ? 'Sifat standartlariga mos.' : 'Sifat talabiga javob bermadi.'
        })
      });
      onNotify?.(`Mahsulot #${pid}: ${status}`);
      await loadRoleData();
      onRefreshCatalog?.();
    } catch (err) {
      onNotify?.(err.message);
    }
  }

  async function resolveComplaint(cid) {
    const resText = complaintResolutions[cid] || 'Nazoratchi tomonidan ko\'rib chiqildi va hal etildi.';
    try {
      await apiRequest(`/api/complaints/${cid}`, {
        method: 'PATCH',
        body: JSON.stringify({ status: 'hal_qilindi', resolution: resText })
      });
      onNotify?.('Shikoyat hal qilindi!');
      await loadRoleData();
    } catch (err) {
      onNotify?.(err.message);
    }
  }

  async function replyTicket(tid) {
    const reply = ticketReplies[tid];
    if (!reply?.trim()) return;
    try {
      await apiRequest(`/api/support/tickets/${tid}`, {
        method: 'PATCH',
        body: JSON.stringify({ support_reply: reply, status: 'yopildi' })
      });
      onNotify?.('Javob yuborildi!');
      await loadRoleData();
    } catch (err) {
      onNotify?.(err.message);
    }
  }

  async function toggleUserStatus(u) {
    const next = u.status === 'faol' ? 'bloklangan' : 'faol';
    try {
      await apiRequest(`/api/admin/users/${u.id}/status`, {
        method: 'PATCH',
        body: JSON.stringify({ status: next })
      });
      onNotify?.(`${u.name} holati: ${next}`);
      await loadRoleData();
    } catch (err) {
      onNotify?.(err.message);
    }
  }

  async function resolveFraud(aid, status) {
    try {
      await apiRequest(`/api/admin/fraud-alerts/${aid}/resolve`, {
        method: 'POST',
        body: JSON.stringify({ status })
      });
      onNotify?.('Xavfsizlik ogohlantirishi yangilandi.');
      await loadRoleData();
    } catch (err) {
      onNotify?.(err.message);
    }
  }
</script>

{#if analytics && (user.role === 'xaridor' || user.role === 'sotuvchi')}
  <div class="panel">
    <div class="section-head" style="margin-top: 0;">
      <h2>📊 {user.role === 'sotuvchi' ? 'Savdolar tahlili' : 'Xaridlar tahlili'}</h2>
    </div>
    <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(140px, 1fr)); gap: 10px; margin-bottom: 12px;">
      <div style="background: var(--sky-tint); padding: 12px; border-radius: 14px;">
        <div style="font-size: 0.75rem; color: var(--muted);">
          {user.role === 'sotuvchi' ? 'Umumiy tushum' : 'Jami xarajat'}
        </div>
        <div style="font-weight: 800; color: var(--navy); font-size: 1rem;">
          {formatUZS(user.role === 'sotuvchi' ? analytics.total_revenue : analytics.total_spent)}
        </div>
      </div>
      <div style="background: var(--bg); padding: 12px; border-radius: 14px;">
        <div style="font-size: 0.75rem; color: var(--muted);">Buyurtmalar</div>
        <div style="font-weight: 800; color: var(--navy); font-size: 1rem;">{analytics.total_orders} ta</div>
      </div>
      <div style="background: var(--bg); padding: 12px; border-radius: 14px;">
        <div style="font-size: 0.75rem; color: var(--muted);">
          {user.role === 'sotuvchi' ? 'Yetkazilgan' : 'Faol kafolatlar'}
        </div>
        <div style="font-weight: 800; color: var(--navy); font-size: 1rem;">
          {user.role === 'sotuvchi' ? analytics.delivered_orders : analytics.active_warranties} ta
        </div>
      </div>
    </div>
    <p style="margin: 0 0 10px; font-size: 0.85rem; color: var(--muted);">{analytics.insight}</p>
    {#if analytics.category_breakdown?.length}
      {@const maxAmt = Math.max(...analytics.category_breakdown.map((c) => c.amount), 1)}
      <div style="display: flex; flex-direction: column; gap: 6px;">
        {#each analytics.category_breakdown as cat}
          <div>
            <div style="display: flex; justify-content: space-between; font-size: 0.8rem;">
              <span>{cat.category} ({cat.count} dona)</span>
              <strong>{formatUZS(cat.amount)}</strong>
            </div>
            <div style="height: 8px; background: var(--bg); border-radius: 999px; overflow: hidden; margin-top: 3px;">
              <div style="height: 100%; background: var(--sky); width: {Math.round((cat.amount / maxAmt) * 100)}%;"></div>
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </div>
{/if}

{#if user.role === 'sotuvchi'}
  <div class="panel">
    <h3 style="margin-top: 0; color: var(--navy);">➕ Yangi mahsulot joylashtirish</h3>
    <form onsubmit={createProduct}>
      <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 10px;">
        <div class="field">
          <label for="p-title">Mahsulot nomi</label>
          <input id="p-title" bind:value={newTitle} placeholder="Masalan: Smart TV 43" required />
        </div>
        <div class="field">
          <label for="p-cat">Kategoriya</label>
          <select id="p-cat" bind:value={newCategory}>
            <option>Elektronika</option>
            <option>Uy texnikasi</option>
            <option>Aksessuarlar</option>
            <option>Kiyim va aksessuar</option>
            <option>Sport va salomatlik</option>
          </select>
        </div>
        <div class="field">
          <label for="p-price">Narx (so'm)</label>
          <input id="p-price" type="number" bind:value={newPrice} placeholder="1500000" required />
        </div>
        <div class="field">
          <label for="p-stock">Soni</label>
          <input id="p-stock" type="number" bind:value={newStock} />
        </div>
        <div class="field">
          <label for="p-warr">Kafolat (oy)</label>
          <input id="p-warr" type="number" bind:value={newWarranty} />
        </div>
        <div class="field">
          <label for="p-emo">Ikonka (emoji)</label>
          <input id="p-emo" bind:value={newEmoji} />
        </div>
      </div>
      <div class="field">
        <label for="p-desc">Tavsif va teglar</label>
        <input id="p-desc" bind:value={newDesc} placeholder="Qisqa tavsif..." />
      </div>
      <button class="btn btn-primary" type="submit">Mahsulotni joylashtirish</button>
    </form>
  </div>

  <div class="panel">
    <h3 style="margin-top: 0; color: var(--navy);">📦 Mening mahsulotlarim ({sellerProducts.length})</h3>
    <div style="display: flex; flex-direction: column; gap: 8px;">
      {#each sellerProducts as prod}
        <div style="display: flex; justify-content: space-between; align-items: center; padding: 10px; background: var(--bg); border-radius: 14px;">
          <div>
            <strong>{prod.image_emoji} {prod.title}</strong>
            <div style="font-size: 0.78rem; color: var(--muted);">
              {formatUZS(prod.price)} · Qoldiq: {prod.stock} · Sifat: {prod.quality_status}
            </div>
          </div>
          <button class="btn btn-outline btn-sm" onclick={() => updatePrice(prod)}>Narxni o'zgartirish</button>
        </div>
      {/each}
    </div>
  </div>

  <div class="panel">
    <h3 style="margin-top: 0; color: var(--navy);">🧾 Kelgan buyurtmalar</h3>
    {#each roleOrders as ord}
      <div style="padding: 10px; background: var(--bg); border-radius: 14px; margin-bottom: 8px;">
        <div style="display: flex; justify-content: space-between; align-items: center;">
          <strong>Buyurtma #{ord.id} — {ord.buyer_name}</strong>
          <span class="badge">{ord.status}</span>
        </div>
        <div style="font-size: 0.82rem; color: var(--muted); margin: 4px 0;">
          {formatUZS(ord.total_amount)} · {ord.delivery_address}
        </div>
        {#if ord.status === 'yangi'}
          <div style="display: flex; gap: 8px; margin-top: 6px;">
            <button class="btn btn-sky btn-sm" onclick={() => changeOrderStatus(ord.id, 'qabul_qilindi')}>Qabul qilish</button>
            <button class="btn btn-danger btn-sm" onclick={() => changeOrderStatus(ord.id, 'bekor_qilindi')}>Bekor qilish</button>
          </div>
        {/if}
      </div>
    {/each}
  </div>
{/if}

{#if user.role === 'yetkazib_beruvchi'}
  <div class="panel">
    <h3 style="margin-top: 0; color: var(--navy);">🚚 Yetkazib berish navbati</h3>
    {#if roleOrders.length === 0}
      <p style="color: var(--muted); font-size: 0.88rem;">Hozircha buyurtmalar yo'q.</p>
    {:else}
      {#each roleOrders as ord}
        <div style="padding: 12px; background: var(--bg); border-radius: 14px; margin-bottom: 10px;">
          <div style="display: flex; justify-content: space-between; align-items: center;">
            <strong>Buyurtma #{ord.id} ({ord.buyer_name})</strong>
            <span class="badge {ord.status === 'yetkazildi' ? 'ok' : 'warn'}">{ord.status}</span>
          </div>
          <div style="font-size: 0.82rem; color: var(--muted); margin: 6px 0;">
            Manzil: {ord.delivery_address} · Summa: {formatUZS(ord.total_amount)}
          </div>
          <div style="display: flex; gap: 8px;">
            {#if ord.status === 'qabul_qilindi'}
              <button class="btn btn-sky btn-sm" onclick={() => changeOrderStatus(ord.id, 'yolda')}>Yo'lga chiqdim</button>
            {/if}
            {#if ord.status === 'qabul_qilindi' || ord.status === 'yolda'}
              <button class="btn btn-primary btn-sm" onclick={() => changeOrderStatus(ord.id, 'yetkazildi')}>Yetkazildi (Kafolat faollashadi)</button>
            {/if}
          </div>
        </div>
      {/each}
    {/if}
  </div>
{/if}

{#if user.role === 'nazoratchi'}
  <div class="panel">
    <h3 style="margin-top: 0; color: var(--navy);">🛡️ Sifat nazorati</h3>
    {#each inspectorData.products as prod}
      <div style="padding: 10px; background: var(--bg); border-radius: 14px; margin-bottom: 8px; display: flex; justify-content: space-between; align-items: center; gap: 10px; flex-wrap: wrap;">
        <div>
          <strong>{prod.image_emoji} {prod.title}</strong>
          <div style="font-size: 0.78rem; color: var(--muted);">
            Holat: <strong>{prod.quality_status}</strong> · Ball: {prod.quality_score}% · {formatUZS(prod.price)}
          </div>
        </div>
        <div style="display: flex; gap: 6px;">
          <button class="btn btn-sky btn-sm" onclick={() => verifyProduct(prod.id, 'tasdiqlangan', 95)}>Tasdiqlash</button>
          <button class="btn btn-danger btn-sm" onclick={() => verifyProduct(prod.id, 'rad_etilgan', 45)}>Rad etish</button>
        </div>
      </div>
    {/each}
  </div>

  <div class="panel">
    <h3 style="margin-top: 0; color: var(--navy);">📋 Xaridorlar shikoyatlari</h3>
    {#each inspectorData.complaints as c}
      <div style="padding: 10px; background: var(--bg); border-radius: 14px; margin-bottom: 8px;">
        <div style="display: flex; justify-content: space-between;">
          <strong>{c.subject} ({c.reporter_name})</strong>
          <span class="badge {c.status === 'hal_qilindi' ? 'ok' : 'warn'}">{c.status}</span>
        </div>
        <p style="margin: 4px 0 8px; font-size: 0.84rem;">{c.description}</p>
        {#if c.status !== 'hal_qilindi'}
          <div style="display: flex; gap: 8px;">
            <input
              type="text"
              placeholder="Qaror izohi..."
              bind:value={complaintResolutions[c.id]}
              style="flex: 1; border: 1px solid var(--border); border-radius: 10px; padding: 6px 10px;"
            />
            <button class="btn btn-primary btn-sm" onclick={() => resolveComplaint(c.id)}>Hal qilish</button>
          </div>
        {:else}
          <div style="font-size: 0.8rem; color: var(--success);">Yechim: {c.resolution}</div>
        {/if}
      </div>
    {/each}
  </div>
{/if}

{#if user.role === 'texnik_yordam' || (user.role === 'xaridor' && supportTickets.length > 0)}
  <div class="panel">
    <h3 style="margin-top: 0; color: var(--navy);">🎧 Texnik yordam va muammo murojaatlari</h3>
    {#each supportTickets as t}
      <div style="padding: 12px; background: var(--bg); border-radius: 14px; margin-bottom: 8px;">
        <div style="display: flex; justify-content: space-between;">
          <strong>#{t.id} [{t.category}] — {t.user_name}</strong>
          <span class="badge {t.status === 'yopildi' ? 'ok' : 'warn'}">{t.status}</span>
        </div>
        <p style="margin: 4px 0; font-size: 0.86rem;"><strong>Muammo:</strong> {t.issue}</p>
        <p style="margin: 4px 0; font-size: 0.82rem; color: var(--muted);"><strong>Aqlli yechim:</strong> {t.auto_solution}</p>
        {#if t.support_reply}
          <div style="font-size: 0.82rem; color: var(--navy); background: var(--white); padding: 6px 10px; border-radius: 10px;">
            <strong>Operator javobi:</strong> {t.support_reply}
          </div>
        {:else if user.role === 'texnik_yordam'}
          <div style="display: flex; gap: 8px; margin-top: 8px;">
            <input
              type="text"
              placeholder="Foydalanuvchiga javob yozing..."
              bind:value={ticketReplies[t.id]}
              style="flex: 1; border: 1px solid var(--border); border-radius: 10px; padding: 6px 10px;"
            />
            <button class="btn btn-primary btn-sm" onclick={() => replyTicket(t.id)}>Yuborish</button>
          </div>
        {/if}
      </div>
    {/each}
  </div>
{/if}

{#if user.role === 'administrator'}
  <div class="panel">
    <h3 style="margin-top: 0; color: var(--navy);">👑 Administrator boshqaruvi</h3>
    <div style="display: flex; gap: 10px; flex-wrap: wrap; margin-bottom: 14px;">
      <span class="badge">Foydalanuvchilar: {adminData.stats?.total_users || 0}</span>
      <span class="badge">Buyurtmalar: {adminData.stats?.total_orders || 0}</span>
      <span class="badge ok">Aylanma: {formatUZS(adminData.stats?.total_volume || 0)}</span>
    </div>

    <h4 style="margin: 10px 0 8px; color: var(--navy);">🚨 Firibgarlikdan himoya ogohlantirishlari</h4>
    {#each adminData.fraud_alerts as al}
      <div style="padding: 10px; background: var(--bg); border-radius: 14px; margin-bottom: 8px;">
        <div style="display: flex; justify-content: space-between; align-items: center;">
          <strong>{al.target_type} #{al.target_id} ({al.severity})</strong>
          <span class="badge {al.status === 'ochiq' ? 'bad' : 'ok'}">{al.status}</span>
        </div>
        <p style="margin: 4px 0 8px; font-size: 0.84rem;">{al.reason}</p>
        {#if al.status === 'ochiq'}
          <div style="display: flex; gap: 8px;">
            <button class="btn btn-sky btn-sm" onclick={() => resolveFraud(al.id, 'tasdiqlandi')}>Tekshirildi</button>
            <button class="btn btn-outline btn-sm" onclick={() => resolveFraud(al.id, 'bekor_qilindi')}>Xavfsiz deb belgilash</button>
          </div>
        {/if}
      </div>
    {/each}

    <h4 style="margin: 14px 0 8px; color: var(--navy);">👥 Foydalanuvchilarni nazorat qilish</h4>
    {#each adminData.users as usr}
      <div style="display: flex; justify-content: space-between; align-items: center; padding: 8px 10px; background: var(--bg); border-radius: 12px; margin-bottom: 6px;">
        <div>
          <strong>{usr.name}</strong> <span class="badge">{roleLabel(usr.role)}</span>
          <div style="font-size: 0.76rem; color: var(--muted);">{usr.email} · {usr.status}</div>
        </div>
        {#if usr.id !== user.id}
          <button
            class="btn btn-sm {usr.status === 'faol' ? 'btn-danger' : 'btn-sky'}"
            onclick={() => toggleUserStatus(usr)}
          >
            {usr.status === 'faol' ? 'Bloklash' : 'Faollashtirish'}
          </button>
        {/if}
      </div>
    {/each}
  </div>
{/if}
