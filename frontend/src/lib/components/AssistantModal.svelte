<script>
  import { apiRequest, formatUZS } from '../api.js';

  let { open = false, onClose, onAddToCart, onVoiceSearch, user } = $props();

  let activeTab = $state('shop'); // shop | voice | solve
  let query = $state('');
  let loading = $state(false);
  let messages = $state([
    {
      sender: 'bot',
      text: "Salom! Men Smart Savdo shaxsiy xarid yordamchingizman. Masalan: '5 mln gacha telefon' yoki 'uy uchun aqlli texnika' deb yozing.",
      recommendations: []
    }
  ]);

  let voiceStatus = $state('Ovozli buyruq berish uchun mikrofon tugmasini bosing.');
  let listening = $state(false);
  let lastTranscript = $state('');

  let issueText = $state('');
  let solveResult = $state(null);
  let solveError = $state('');

  async function sendAssistantQuery(textOverride) {
    const text = (textOverride ?? query).trim();
    if (!text) return;
    if (!textOverride) query = '';
    messages = [...messages, { sender: 'user', text, recommendations: [] }];
    loading = true;
    try {
      const res = await apiRequest('/api/assistant/chat', {
        method: 'POST',
        body: JSON.stringify({ message: text })
      });
      messages = [
        ...messages,
        {
          sender: 'bot',
          text: res.reply,
          recommendations: res.recommendations || []
        }
      ];
      speakIfSupported(res.reply);
    } catch (e) {
      messages = [...messages, { sender: 'bot', text: e.message, recommendations: [] }];
    } finally {
      loading = false;
    }
  }

  function speakIfSupported(text) {
    if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
      const u = new SpeechSynthesisUtterance(text);
      u.lang = 'uz-UZ';
      window.speechSynthesis.cancel();
      window.speechSynthesis.speak(u);
    }
  }

  function startVoiceAssistant() {
    const SpeechRec = window.SpeechRecognition || window.webkitSpeechRecognition;
    if (!SpeechRec) {
      voiceStatus = "Brauzeringiz Web Speech API ni qo'llab-quvvatlamaydi. Quyidagi tezkor buyruqlardan foydalaning.";
      return;
    }
    const rec = new SpeechRec();
    rec.lang = 'uz-UZ';
    rec.interimResults = false;
    listening = true;
    voiceStatus = 'Tinglayapman... Gapiring (masalan: "noutbuk qidir")';

    rec.onresult = (ev) => {
      const transcript = ev.results[0][0].transcript;
      lastTranscript = transcript;
      voiceStatus = `Eshitildi: "${transcript}"`;
      listening = false;
      onVoiceSearch?.(transcript);
    };
    rec.onerror = () => {
      listening = false;
      voiceStatus = "Ovozni aniqlab bo'lmadi. Qayta urinib ko'ring yoki tezkor buyruqni bosing.";
    };
    rec.onend = () => {
      listening = false;
    };
    rec.start();
  }

  async function handleSolveIssue(e) {
    e.preventDefault();
    solveError = '';
    solveResult = null;
    if (!user) {
      solveError = 'Muammoni yuborish uchun Profil orqali tizimga kiring.';
      return;
    }
    if (!issueText.trim()) return;
    loading = true;
    try {
      solveResult = await apiRequest('/api/support/solve', {
        method: 'POST',
        body: JSON.stringify({ issue: issueText })
      });
      issueText = '';
    } catch (err) {
      solveError = err.message;
    } finally {
      loading = false;
    }
  }
</script>

{#if open}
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
        <h3>✨ Aqlli yordamchi</h3>
        <button class="btn btn-outline btn-sm" onclick={onClose}>Yopish</button>
      </div>

      <div class="chip-row" style="margin-bottom: 14px;">
        <button class="chip {activeTab === 'shop' ? 'active' : ''}" onclick={() => (activeTab = 'shop')}>
          🤖 Xarid yordamchisi
        </button>
        <button class="chip {activeTab === 'voice' ? 'active' : ''}" onclick={() => (activeTab = 'voice')}>
          🎙️ Ovozli yordamchi
        </button>
        <button class="chip {activeTab === 'solve' ? 'active' : ''}" onclick={() => (activeTab = 'solve')}>
          🧩 Muammoni hal qilish
        </button>
      </div>

      {#if activeTab === 'shop'}
        <div style="max-height: 310px; overflow-y: auto; display: flex; flex-direction: column; gap: 10px; margin-bottom: 12px;">
          {#each messages as msg}
            <div
              style="padding: 10px 14px; border-radius: 16px; font-size: 0.88rem; max-width: 92%;
              align-self: {msg.sender === 'user' ? 'flex-end' : 'flex-start'};
              background: {msg.sender === 'user' ? 'var(--navy)' : 'var(--sky-tint)'};
              color: {msg.sender === 'user' ? 'var(--white)' : 'var(--text)'};"
            >
              <div>{msg.text}</div>
              {#if msg.recommendations?.length}
                <div style="margin-top: 8px; display: flex; flex-direction: column; gap: 6px;">
                  {#each msg.recommendations as prod}
                    <div style="background: var(--white); padding: 8px 10px; border-radius: 12px; display: flex; justify-content: space-between; align-items: center; gap: 8px; border: 1px solid var(--border);">
                      <div>
                        <div style="font-weight: 700; color: var(--navy); font-size: 0.84rem;">
                          {prod.image_emoji} {prod.title}
                        </div>
                        <div style="font-size: 0.76rem; color: var(--muted);">
                          {formatUZS(prod.price)} · Sifat {prod.quality_score}%
                        </div>
                      </div>
                      <button class="btn btn-sky btn-sm" onclick={() => onAddToCart(prod)}>+ Savat</button>
                    </div>
                  {/each}
                </div>
              {/if}
            </div>
          {/each}
        </div>

        <form onsubmit={(e) => { e.preventDefault(); sendAssistantQuery(); }} style="display: flex; gap: 8px;">
          <input
            type="text"
            placeholder="Masalan: 5 mln gacha smartfon..."
            bind:value={query}
            style="flex: 1; border: 1px solid var(--border); border-radius: 14px; padding: 10px 12px;"
          />
          <button class="btn btn-primary" type="submit" disabled={loading}>
            {loading ? '...' : 'Yuborish'}
          </button>
        </form>
      {:else if activeTab === 'voice'}
        <div class="panel" style="text-align: center;">
          <button
            class="btn {listening ? 'btn-danger' : 'btn-sky'}"
            style="border-radius: 999px; padding: 16px 26px; font-size: 1rem;"
            onclick={startVoiceAssistant}
          >
            {listening ? '🔴 Tinglanmoqda...' : '🎙️ Ovozli buyruq berish'}
          </button>
          <p style="font-size: 0.86rem; color: var(--muted); margin-top: 12px;">{voiceStatus}</p>
          {#if lastTranscript}
            <div class="badge ok">Oxirgi buyruq: {lastTranscript}</div>
          {/if}
          <div style="margin-top: 14px; text-align: left;">
            <div style="font-size: 0.8rem; font-weight: 700; color: var(--navy); margin-bottom: 8px;">
              Tezkor ovozli/matnli namunalar:
            </div>
            <div style="display: flex; flex-wrap: wrap; gap: 6px;">
              <button class="chip" onclick={() => { activeTab = 'shop'; sendAssistantQuery('2 mln gacha aqlli soat'); }}>
                "2 mln gacha aqlli soat"
              </button>
              <button class="chip" onclick={() => { onVoiceSearch?.('noutbuk'); onClose(); }}>
                "Noutbuk qidir"
              </button>
              <button class="chip" onclick={() => { activeTab = 'shop'; sendAssistantQuery('uy uchun robot changyutgich'); }}>
                "Uy uchun changyutgich"
              </button>
            </div>
          </div>
        </div>
      {:else}
        <form onsubmit={handleSolveIssue}>
          <div class="field">
            <label for="issue-input">Muammoingizni qisqacha yozing</label>
            <textarea
              id="issue-input"
              rows="3"
              placeholder="Masalan: Kafolat muddati bo'yicha murojaat qilmoqchiman yoki buyurtmam kechikmoqda..."
              bind:value={issueText}
            ></textarea>
          </div>
          <button class="btn btn-primary" type="submit" disabled={loading}>
            {loading ? 'Tahlil qilinmoqda...' : 'Aqlli yechim olish'}
          </button>
        </form>

        {#if solveError}
          <p style="color: var(--danger); font-size: 0.84rem; margin-top: 10px;">{solveError}</p>
        {/if}

        {#if solveResult}
          <div class="panel" style="margin-top: 12px; background: var(--sky-tint);">
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 6px;">
              <strong style="color: var(--navy);">Tavsiya etilgan yechim</strong>
              <span class="badge ok">{solveResult.category}</span>
            </div>
            <p style="margin: 0 0 8px; font-size: 0.88rem;">{solveResult.auto_solution}</p>
            <div style="font-size: 0.78rem; color: var(--muted);">
              Biriktirilgan mas'ul: <strong>{solveResult.assigned_role}</strong> · Holat: <strong>{solveResult.status}</strong>
            </div>
          </div>
        {/if}
      {/if}
    </div>
  </div>
{/if}
