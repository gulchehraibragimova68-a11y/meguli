<script>
  import { onMount } from 'svelte';
  import { apiRequest, formatUZS, getToken, setToken, ROLES, roleLabel } from './lib/api.js';
  import AssistantModal from './lib/components/AssistantModal.svelte';
  import ProductDetailModal from './lib/components/ProductDetailModal.svelte';
  import StoreContactModal from './lib/components/StoreContactModal.svelte';
  import RoleWorkspace from './lib/components/RoleWorkspace.svelte';

  let activeTab = $state('home'); // home | categories | cart | orders | profile
  let backendOnline = $state(true);
  let toastMsg = $state('');

  let user = $state(null);
  let products = $state([]);
  let categories = $state([]);
  let stores = $state([]);

  let searchQuery = $state('');
  let selectedCategory = $state('Barchasi');
  let maxPriceFilter = $state('');
  let voiceListening = $state(false);

  let cart = $state([]);
  let deliveryAddress = $state('Toshkent, Chilonzor 9-kvartal');
  let paymentMethod = $state('Uzcard / Humo');

  let orders = $state([]);
  let warranties = $state([]);
  let lifecycle = $state([]);
  let ordersSubTab = $state('orders'); // orders | warranties | lifecycle

  // Modals
  let assistantOpen = $state(false);
  let selectedProductId = $state(null);
  let selectedStore = $state(null);

  // Auth form
  let authMode = $state('login');
  let authName = $state('');
  let authEmail = $state('');
  let authPassword = $state('');
  let authRole = $state('xaridor');

  // Warranty claim & lifecycle edit state
  let claimDrafts = $state({});
  let lifecycleStages = $state({});

  onMount(async () => {
    const savedCart = localStorage.getItem('smart_savdo_cart');
    if (savedCart) {
      try {
        cart = JSON.parse(savedCart);
      } catch {
        cart = [];
      }
    }

    await initSession();
    await loadCatalog();
  });

  function showToast(msg) {
    toastMsg = msg;
    setTimeout(() => {
      if (toastMsg === msg) toastMsg = '';
    }, 3200);
  }

  async function initSession() {
    if (getToken()) {
      try {
        const res = await apiRequest('/api/auth/me');
        user = res.user;
        return;
      } catch {
        setToken('');
      }
    }
    // Default sign-in as Buyer demo account for seamless first experience if backend is online.
    try {
      const res = await apiRequest('/api/auth/switch-role', {
        method: 'POST',
        body: JSON.stringify({ role: 'xaridor' })
      });
      setToken(res.token);
      user = res.user;
      backendOnline = true;
    } catch {
      backendOnline = false;
    }
  }

  async function loadCatalog() {
    try {
      const params = new URLSearchParams();
      if (searchQuery.trim()) params.set('q', searchQuery.trim());
      if (selectedCategory && selectedCategory !== 'Barchasi') params.set('category', selectedCategory);
      if (maxPriceFilter) params.set('max_price', maxPriceFilter);

      const [pRes, cRes, sRes] = await Promise.all([
        apiRequest(`/api/products?${params.toString()}`),
        apiRequest('/api/categories'),
        apiRequest('/api/stores')
      ]);
      products = pRes.products || [];
      categories = cRes.categories || [];
      stores = sRes.stores || [];
      backendOnline = true;
    } catch {
      backendOnline = false;
    }
  }

  async function loadOrdersSection() {
    if (!user) return;
    try {
      const [oRes, wRes, lRes] = await Promise.all([
        apiRequest('/api/orders'),
        apiRequest('/api/warranties'),
        apiRequest('/api/lifecycle')
      ]);
      orders = oRes.orders || [];
      warranties = wRes.warranties || [];
      lifecycle = lRes.lifecycle || [];
    } catch (err) {
      showToast(err.message);
    }
  }

  function saveCart(next) {
    cart = next;
    localStorage.setItem('smart_savdo_cart', JSON.stringify(next));
  }

  function addToCart(prod) {
    const idx = cart.findIndex((i) => i.product.id === prod.id);
    if (idx >= 0) {
      const copy = [...cart];
      copy[idx] = { ...copy[idx], quantity: copy[idx].quantity + 1 };
      saveCart(copy);
    } else {
      saveCart([...cart, { product: prod, quantity: 1 }]);
    }
    showToast(`"${prod.title}" savatga qo'shildi`);
  }

  function updateCartQty(pid, delta) {
    const next = cart
      .map((item) => (item.product.id === pid ? { ...item, quantity: item.quantity + delta } : item))
      .filter((item) => item.quantity > 0);
    saveCart(next);
  }

  let cartTotal = $derived(cart.reduce((sum, i) => sum + i.product.price * i.quantity, 0));
  let cartCount = $derived(cart.reduce((sum, i) => sum + i.quantity, 0));

  async function checkout() {
    if (!user) {
      activeTab = 'profile';
      showToast('Buyurtma berish uchun avval tizimga kiring.');
      return;
    }
    if (user.role !== 'xaridor') {
      showToast('Buyurtma berish uchun Xaridor roliga o\'ting.');
      return;
    }
    if (cart.length === 0) return;

    try {
      const res = await apiRequest('/api/orders', {
        method: 'POST',
        body: JSON.stringify({
          items: cart.map((i) => ({ product_id: i.product.id, quantity: i.quantity })),
          delivery_address: deliveryAddress,
          payment_method: paymentMethod
        })
      });
      saveCart([]);
      showToast(`Buyurtma #${res.id} muvaffaqiyatli rasmiylashtirildi!`);
      activeTab = 'orders';
      await loadOrdersSection();
    } catch (err) {
      showToast(err.message);
    }
  }

  async function switchRole(roleId) {
    try {
      const res = await apiRequest('/api/auth/switch-role', {
        method: 'POST',
        body: JSON.stringify({ role: roleId })
      });
      setToken(res.token);
      user = res.user;
      backendOnline = true;
      showToast(`Rol o'zgartirildi: ${roleLabel(roleId)}`);
      if (activeTab === 'orders') await loadOrdersSection();
    } catch (err) {
      showToast(err.message);
    }
  }

  async function handleAuthSubmit(e) {
    e.preventDefault();
    try {
      const endpoint = authMode === 'login' ? '/api/auth/login' : '/api/auth/register';
      const body =
        authMode === 'login'
          ? { email: authEmail, password: authPassword }
          : { name: authName, email: authEmail, password: authPassword, role: authRole, phone: '+998900000000' };
      const res = await apiRequest(endpoint, { method: 'POST', body: JSON.stringify(body) });
      setToken(res.token);
      user = res.user;
      showToast(`Xush kelibsiz, ${user.name}!`);
    } catch (err) {
      showToast(err.message);
    }
  }

  function startVoiceSearch() {
    const SpeechRec = window.SpeechRecognition || window.webkitSpeechRecognition;
    if (!SpeechRec) {
      assistantOpen = true;
      return;
    }
    const rec = new SpeechRec();
    rec.lang = 'uz-UZ';
    voiceListening = true;
    rec.onresult = async (ev) => {
      searchQuery = ev.results[0][0].transcript;
      voiceListening = false;
      await loadCatalog();
    };
    rec.onerror = () => {
      voiceListening = false;
      showToast('Ovozli qidiruvda xatolik yuz berdi');
    };
    rec.onend = () => (voiceListening = false);
    rec.start();
  }

  async function claimWarranty(wid) {
    const reason = claimDrafts[wid] || 'Texnik ko\'rik va kafolat xizmati so\'rovi';
    try {
      await apiRequest(`/api/warranties/${wid}/claim`, {
        method: 'POST',
        body: JSON.stringify({ reason })
      });
      showToast('Kafolat murojaati yuborildi!');
      await loadOrdersSection();
    } catch (err) {
      showToast(err.message);
    }
  }

  async function updateLifecycle(lc) {
    const nextStage = lifecycleStages[lc.id] || lc.stage;
    try {
      await apiRequest('/api/lifecycle', {
        method: 'POST',
        body: JSON.stringify({
          id: lc.id,
          product_id: lc.product_id,
          stage: nextStage,
          condition: lc.condition,
          note: `Bosqich "${nextStage}" ga yangilandi`
        })
      });
      showToast('Mahsulotning keyingi taqdiri yangilandi!');
      await loadOrdersSection();
    } catch (err) {
      showToast(err.message);
    }
  }

  function openTab(tab) {
    activeTab = tab;
    if (tab === 'orders') loadOrdersSection();
  }
</script>

{#if toastMsg}
  <div class="toast">{toastMsg}</div>
{/if}

<div class="app-shell">
  <!-- Header: Smart Savdo logotipi & Mahsulot qidirish oynasi -->
  <header class="top-header">
    <div class="header-row">
      <div class="brand">
        <div class="brand-logo">S</div>
        <div>
          <h1 class="brand-title">Smart Savdo</h1>
          <p class="brand-sub">Aqlli va xavfsiz savdo platformasi</p>
        </div>
      </div>

      <button class="role-pill" onclick={() => openTab('profile')}>
        {user ? roleLabel(user.role) : 'Kirish'}
      </button>
    </div>

    <form
      class="search-box"
      onsubmit={(e) => {
        e.preventDefault();
        loadCatalog();
      }}
    >
      <input
        type="text"
        placeholder="Aqlli qidiruv: masalan, telefon, noutbuk, robot..."
        bind:value={searchQuery}
        oninput={() => loadCatalog()}
      />
      <button
        type="button"
        class="icon-btn {voiceListening ? 'listening' : ''}"
        title="Ovozli qidiruv"
        onclick={startVoiceSearch}
      >
        🎙️
      </button>
      <button type="submit" class="icon-btn" title="Qidirish">🔍</button>
    </form>
  </header>

  <main class="main-content">
    {#if !backendOnline}
      <div class="backend-banner">
        <strong>Go Backend ulanmagan:</strong> Ma'lumotlarni ko'rish uchun backend serverini ishga tushiring:
        <code>cd backend && go run ./cmd/server</code> (http://localhost:8080).
      </div>
    {/if}

    {#if activeTab === 'home'}
      <!-- Kategoriyalar bo'limi -->
      <div class="section-head" style="margin-top: 4px;">
        <h2>Kategoriyalar</h2>
        <span class="section-sub">{categories.length} ta bo'lim</span>
      </div>
      <div class="chip-row">
        <button
          class="chip {selectedCategory === 'Barchasi' ? 'active' : ''}"
          onclick={() => {
            selectedCategory = 'Barchasi';
            loadCatalog();
          }}
        >
          Barchasi
        </button>
        {#each categories as cat}
          <button
            class="chip {selectedCategory === cat.name ? 'active' : ''}"
            onclick={() => {
              selectedCategory = cat.name;
              loadCatalog();
            }}
          >
            {cat.name} ({cat.count})
          </button>
        {/each}
      </div>

      <!-- Tavsiya etilgan mahsulotlar -->
      <div class="section-head">
        <h2>Tavsiya etilgan mahsulotlar</h2>
        <span class="section-sub">{products.length} ta mahsulot</span>
      </div>

      {#if products.length === 0}
        <div class="panel" style="text-align: center; color: var(--muted);">
          So'rovingizga mos mahsulot topilmadi.
        </div>
      {:else}
        <div class="product-grid">
          {#each products as prod}
            <article class="product-card">
              <div>
                <button
                  type="button"
                  class="product-thumb"
                  onclick={() => (selectedProductId = prod.id)}
                >
                  <span>{prod.image_emoji}</span>
                  <span class="quality-badge {prod.quality_status === 'tasdiqlangan' ? 'verified' : ''}">
                    🛡️ {prod.quality_score}%
                  </span>
                </button>
                <button
                  type="button"
                  class="product-title-btn"
                  onclick={() => (selectedProductId = prod.id)}
                >
                  <h3 class="product-title">{prod.title}</h3>
                </button>
                <div class="product-meta">
                  <span>{prod.store_name || prod.category}</span>
                  <span>⭐ {prod.rating}</span>
                </div>
              </div>

              <div>
                <div class="product-price">{formatUZS(prod.price)}</div>
                <div style="display: flex; gap: 6px;">
                  <button class="btn btn-primary btn-sm" style="flex: 1;" onclick={() => addToCart(prod)}>
                    🛒 Savatga
                  </button>
                  <button class="btn btn-outline btn-sm" onclick={() => (selectedProductId = prod.id)}>
                    Ko'rish
                  </button>
                </div>
              </div>
            </article>
          {/each}
        </div>
      {/if}

      <!-- Yaqin atrofdagi do'konlar -->
      <div class="section-head" style="margin-top: 26px;">
        <h2>Yaqin atrofdagi do'konlar</h2>
        <span class="section-sub">Mahalliy hamkorlar</span>
      </div>
      <div class="store-grid">
        {#each stores as st}
          <div class="store-card">
            <div class="store-top">
              <div>
                <strong style="color: var(--navy);">{st.name}</strong>
                <div style="font-size: 0.78rem; color: var(--muted);">{st.category} · ⭐ {st.rating}</div>
              </div>
              <span class="distance-pill">📍 {st.distance_km} km</span>
            </div>
            <div style="font-size: 0.82rem; color: var(--muted);">
              {st.address} · 🕒 {st.working_hours}
            </div>
            <button class="btn btn-sky btn-sm" onclick={() => (selectedStore = st)}>
              💬 Do'kon bilan bog'lanish
            </button>
          </div>
        {/each}
      </div>
    {:else if activeTab === 'categories'}
      <div class="panel">
        <h2 style="margin-top: 0; color: var(--navy);">Kategoriyalar va aqlli filtr</h2>
        <div style="display: flex; gap: 10px; flex-wrap: wrap; align-items: flex-end; margin-bottom: 14px;">
          <div class="field" style="flex: 1; min-width: 180px; margin-bottom: 0;">
            <label for="max-pr">Maksimal narx (so'm)</label>
            <input id="max-pr" type="number" placeholder="Masalan: 5000000" bind:value={maxPriceFilter} />
          </div>
          <button class="btn btn-primary" onclick={loadCatalog}>Filtrlash</button>
          <button
            class="btn btn-outline"
            onclick={() => {
              maxPriceFilter = '';
              selectedCategory = 'Barchasi';
              searchQuery = '';
              loadCatalog();
            }}
          >
            Tozalash
          </button>
        </div>

        <div class="chip-row">
          <button
            class="chip {selectedCategory === 'Barchasi' ? 'active' : ''}"
            onclick={() => {
              selectedCategory = 'Barchasi';
              loadCatalog();
            }}
          >
            Barchasi
          </button>
          {#each categories as cat}
            <button
              class="chip {selectedCategory === cat.name ? 'active' : ''}"
              onclick={() => {
                selectedCategory = cat.name;
                loadCatalog();
              }}
            >
              {cat.name} ({cat.count})
            </button>
          {/each}
        </div>
      </div>

      <div class="product-grid">
        {#each products as prod}
          <article class="product-card">
            <div>
              <button type="button" class="product-thumb" onclick={() => (selectedProductId = prod.id)}>
                <span>{prod.image_emoji}</span>
                <span class="quality-badge verified">🛡️ {prod.quality_score}%</span>
              </button>
              <button type="button" class="product-title-btn" onclick={() => (selectedProductId = prod.id)}>
                <h3 class="product-title">{prod.title}</h3>
              </button>
              <div class="product-meta">
                <span>{prod.category}</span>
                <span>{prod.warranty_months} oy kafolat</span>
              </div>
            </div>
            <div>
              <div class="product-price">{formatUZS(prod.price)}</div>
              <button class="btn btn-primary btn-sm" style="width: 100%;" onclick={() => addToCart(prod)}>
                🛒 Savatga qo'shish
              </button>
            </div>
          </article>
        {/each}
      </div>
    {:else if activeTab === 'cart'}
      <div class="panel">
        <h2 style="margin-top: 0; color: var(--navy);">🛒 Savat ({cartCount} ta)</h2>
        {#if cart.length === 0}
          <p style="color: var(--muted);">Savatingiz bo'sh. Bosh sahifadan mahsulot tanlang.</p>
          <button class="btn btn-sky" onclick={() => openTab('home')}>Mahsulotlarni ko'rish</button>
        {:else}
          <div style="display: flex; flex-direction: column; gap: 10px; margin-bottom: 16px;">
            {#each cart as item}
              <div style="display: flex; justify-content: space-between; align-items: center; background: var(--bg); padding: 12px; border-radius: 16px; gap: 10px;">
                <div>
                  <strong style="color: var(--navy);">{item.product.image_emoji} {item.product.title}</strong>
                  <div style="font-size: 0.82rem; color: var(--muted);">
                    {formatUZS(item.product.price)} × {item.quantity}
                  </div>
                </div>
                <div style="display: flex; align-items: center; gap: 8px;">
                  <button class="btn btn-outline btn-sm" onclick={() => updateCartQty(item.product.id, -1)}>-</button>
                  <strong>{item.quantity}</strong>
                  <button class="btn btn-outline btn-sm" onclick={() => updateCartQty(item.product.id, 1)}>+</button>
                </div>
              </div>
            {/each}
          </div>

          <div class="field">
            <label for="addr">Yetkazib berish manzili</label>
            <input id="addr" bind:value={deliveryAddress} />
          </div>
          <div class="field">
            <label for="pay">To'lov usuli</label>
            <select id="pay" bind:value={paymentMethod}>
              <option>Uzcard / Humo</option>
              <option>Naqd</option>
              <option>Muddatli to'lov</option>
            </select>
          </div>

          <div style="display: flex; justify-content: space-between; align-items: center; margin-top: 14px;">
            <div>
              <div style="font-size: 0.8rem; color: var(--muted);">Jami summa:</div>
              <div style="font-size: 1.25rem; font-weight: 800; color: var(--navy);">{formatUZS(cartTotal)}</div>
            </div>
            <button class="btn btn-primary" onclick={checkout}>Buyurtma berish</button>
          </div>
        {/if}
      </div>
    {:else if activeTab === 'orders'}
      <div class="chip-row" style="margin-bottom: 14px;">
        <button class="chip {ordersSubTab === 'orders' ? 'active' : ''}" onclick={() => (ordersSubTab = 'orders')}>
          📦 Buyurtmalar ({orders.length})
        </button>
        <button class="chip {ordersSubTab === 'warranties' ? 'active' : ''}" onclick={() => (ordersSubTab = 'warranties')}>
          🛡️ Aqlli kafolat ({warranties.length})
        </button>
        <button class="chip {ordersSubTab === 'lifecycle' ? 'active' : ''}" onclick={() => (ordersSubTab = 'lifecycle')}>
          ♻️ Keyingi taqdir ({lifecycle.length})
        </button>
      </div>

      {#if ordersSubTab === 'orders'}
        {#if orders.length === 0}
          <div class="panel" style="color: var(--muted);">Hozircha buyurtmalar yo'q.</div>
        {:else}
          {#each orders as ord}
            <div class="panel">
              <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
                <strong style="color: var(--navy);">Buyurtma #{ord.id}</strong>
                <span class="badge {ord.status === 'yetkazildi' ? 'ok' : ord.status === 'bekor_qilindi' ? 'bad' : 'warn'}">
                  {ord.status}
                </span>
              </div>
              <div style="font-size: 0.82rem; color: var(--muted); margin-bottom: 8px;">
                Manzil: {ord.delivery_address} · To'lov: {ord.payment_method}
              </div>
              {#each ord.items as it}
                <div style="font-size: 0.86rem; display: flex; justify-content: space-between;">
                  <span>{it.product_title} × {it.quantity}</span>
                  <span>{formatUZS(it.unit_price * it.quantity)}</span>
                </div>
              {/each}
              <div style="margin-top: 10px; font-weight: 800; color: var(--navy); text-align: right;">
                Jami: {formatUZS(ord.total_amount)}
              </div>
            </div>
          {/each}
        {/if}
      {:else if ordersSubTab === 'warranties'}
        <div class="panel">
          <h3 style="margin-top: 0; color: var(--navy);">🛡️ Aqlli kafolat tizimi</h3>
          {#if warranties.length === 0}
            <p style="color: var(--muted);">Yetkazib berilgan buyurtmalaringiz uchun raqamli kafolat shu yerda paydo bo'ladi.</p>
          {:else}
            {#each warranties as wr}
              <div style="background: var(--bg); padding: 12px; border-radius: 14px; margin-bottom: 10px;">
                <div style="display: flex; justify-content: space-between; align-items: center;">
                  <strong>{wr.product_title}</strong>
                  <span class="badge {wr.status === 'faol' ? 'ok' : 'warn'}">{wr.status}</span>
                </div>
                <div style="font-size: 0.8rem; color: var(--muted); margin: 4px 0 8px;">
                  Seriya kodi: <code>{wr.serial_code}</code> · Muddati: {new Date(wr.valid_until).toLocaleDateString('uz-UZ')}
                </div>
                {#if wr.status === 'faol' && user?.role === 'xaridor'}
                  <div style="display: flex; gap: 8px;">
                    <input
                      type="text"
                      placeholder="Kafolat murojaati sababi..."
                      bind:value={claimDrafts[wr.id]}
                      style="flex: 1; border: 1px solid var(--border); border-radius: 10px; padding: 6px 10px;"
                    />
                    <button class="btn btn-sky btn-sm" onclick={() => claimWarranty(wr.id)}>Kafolatga murojaat</button>
                  </div>
                {:else if wr.claim_reason}
                  <div style="font-size: 0.8rem; color: var(--navy);">Murojaat: {wr.claim_reason}</div>
                {/if}
              </div>
            {/each}
          {/if}
        </div>
      {:else}
        <div class="panel">
          <h3 style="margin-top: 0; color: var(--navy);">♻️ Mahsulotning keyingi taqdiri</h3>
          <p style="font-size: 0.84rem; color: var(--muted);">
            Xarid qilingan mahsulotingizning keyingi bosqichini boshqaring: foydalanish, servis, qayta sotish, trade-in yoki utilizatsiya.
          </p>
          {#each lifecycle as lc}
            <div style="background: var(--bg); padding: 12px; border-radius: 14px; margin-bottom: 10px;">
              <div style="display: flex; justify-content: space-between; align-items: center;">
                <strong>{lc.product_title}</strong>
                <span class="badge">{lc.stage}</span>
              </div>
              <div style="font-size: 0.8rem; color: var(--muted); margin: 4px 0 8px;">
                Holat: {lc.condition} · {lc.note}
              </div>
              {#if user?.role === 'xaridor'}
                <div style="display: flex; gap: 8px;">
                  <select
                    value={lifecycleStages[lc.id] || lc.stage}
                    onchange={(e) => (lifecycleStages[lc.id] = e.currentTarget.value)}
                    style="flex: 1; border: 1px solid var(--border); border-radius: 10px; padding: 6px 10px;"
                  >
                    <option value="foydalanilmoqda">Foydalanilmoqda</option>
                    <option value="servis">Servis / Ta'mirlash</option>
                    <option value="qayta_sotish">Qayta sotishga chiqarish</option>
                    <option value="trade_in">Trade-in (Almashtirish)</option>
                    <option value="utilizatsiya">Ekologik utilizatsiya</option>
                  </select>
                  <button class="btn btn-primary btn-sm" onclick={() => updateLifecycle(lc)}>Saqlash</button>
                </div>
              {/if}
            </div>
          {/each}
        </div>
      {/if}
    {:else if activeTab === 'profile'}
      <!-- Profil & 6 ta rol boshqaruvi -->
      <div class="panel">
        <div style="display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 10px;">
          <div>
            <h2 style="margin: 0; color: var(--navy);">{user ? user.name : 'Mehmon'}</h2>
            <div style="font-size: 0.84rem; color: var(--muted);">
              {user ? `${user.email} · ${roleLabel(user.role)}` : 'Tizimga kiring yoki quyidagi rolni tanlang'}
            </div>
          </div>
          {#if user}
            <button
              class="btn btn-outline btn-sm"
              onclick={() => {
                setToken('');
                user = null;
                showToast('Tizimdan chiqildi');
              }}
            >
              Chiqish
            </button>
          {/if}
        </div>

        <h4 style="margin: 16px 0 8px; color: var(--navy);">Tezkor rol almashish (6 ta rol)</h4>
        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 8px;">
          {#each ROLES as r}
            <button
              class="btn {user?.role === r.id ? 'btn-primary' : 'btn-outline'}"
              style="flex-direction: column; align-items: flex-start; text-align: left; padding: 10px 12px;"
              onclick={() => switchRole(r.id)}
            >
              <span>{r.icon} {r.label}</span>
              <span style="font-size: 0.7rem; font-weight: 400; opacity: 0.85;">{r.desc}</span>
            </button>
          {/each}
        </div>
      </div>

      {#if user}
        <RoleWorkspace {user} onNotify={showToast} onRefreshCatalog={loadCatalog} />
      {:else}
        <div class="panel">
          <div style="display: flex; gap: 8px; margin-bottom: 12px;">
            <button class="chip {authMode === 'login' ? 'active' : ''}" onclick={() => (authMode = 'login')}>Kirish</button>
            <button class="chip {authMode === 'register' ? 'active' : ''}" onclick={() => (authMode = 'register')}>
              Ro'yxatdan o'tish
            </button>
          </div>
          <form onsubmit={handleAuthSubmit}>
            {#if authMode === 'register'}
              <div class="field">
                <label for="au-name">Ism familiya</label>
                <input id="au-name" bind:value={authName} required />
              </div>
              <div class="field">
                <label for="au-role">Rol</label>
                <select id="au-role" bind:value={authRole}>
                  <option value="xaridor">Xaridor</option>
                  <option value="sotuvchi">Sotuvchi</option>
                  <option value="yetkazib_beruvchi">Yetkazib beruvchi</option>
                </select>
              </div>
            {/if}
            <div class="field">
              <label for="au-email">Email</label>
              <input id="au-email" type="email" bind:value={authEmail} placeholder="xaridor@smartsavdo.uz" required />
            </div>
            <div class="field">
              <label for="au-pass">Parol (demo: 123456)</label>
              <input id="au-pass" type="password" bind:value={authPassword} required />
            </div>
            <button class="btn btn-primary" type="submit">
              {authMode === 'login' ? 'Tizimga kirish' : "Ro'yxatdan o'tish"}
            </button>
          </form>
        </div>
      {/if}
    {/if}
  </main>

  <!-- Aqlli yordamchi tugmasi -->
  <button class="fab-assistant" onclick={() => (assistantOpen = true)}>
    ✨ Aqlli yordamchi
  </button>

  <!-- Pastki menyu: Bosh sahifa, Kategoriyalar, Savat, Buyurtmalar, Profil -->
  <nav class="bottom-nav" aria-label="Pastki menyu">
    <button class="nav-item {activeTab === 'home' ? 'active' : ''}" onclick={() => openTab('home')}>
      <span class="nav-icon">🏠</span>
      <span>Bosh sahifa</span>
    </button>
    <button class="nav-item {activeTab === 'categories' ? 'active' : ''}" onclick={() => openTab('categories')}>
      <span class="nav-icon">🗂️</span>
      <span>Kategoriyalar</span>
    </button>
    <button class="nav-item {activeTab === 'cart' ? 'active' : ''}" onclick={() => openTab('cart')}>
      <span class="nav-icon">🛒</span>
      {#if cartCount > 0}
        <span class="cart-dot">{cartCount}</span>
      {/if}
      <span>Savat</span>
    </button>
    <button class="nav-item {activeTab === 'orders' ? 'active' : ''}" onclick={() => openTab('orders')}>
      <span class="nav-icon">📦</span>
      <span>Buyurtmalar</span>
    </button>
    <button class="nav-item {activeTab === 'profile' ? 'active' : ''}" onclick={() => openTab('profile')}>
      <span class="nav-icon">👤</span>
      <span>Profil</span>
    </button>
  </nav>
</div>

<AssistantModal
  open={assistantOpen}
  {user}
  onClose={() => (assistantOpen = false)}
  onAddToCart={addToCart}
  onVoiceSearch={(q) => {
    searchQuery = q;
    activeTab = 'home';
    loadCatalog();
  }}
/>

<ProductDetailModal
  productId={selectedProductId}
  {user}
  onClose={() => (selectedProductId = null)}
  onAddToCart={addToCart}
  onNotify={showToast}
/>

<StoreContactModal
  store={selectedStore}
  {user}
  onClose={() => (selectedStore = null)}
  onNotify={showToast}
/>
