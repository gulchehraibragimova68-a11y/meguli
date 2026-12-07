const TOKEN_KEY = 'smart_savdo_token';

export function getToken() {
  return localStorage.getItem(TOKEN_KEY) || '';
}

export function setToken(token) {
  if (token) {
    localStorage.setItem(TOKEN_KEY, token);
  } else {
    localStorage.removeItem(TOKEN_KEY);
  }
}

export async function apiRequest(path, options = {}) {
  const token = getToken();
  const headers = {
    'Content-Type': 'application/json',
    ...(options.headers || {})
  };
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const res = await fetch(path, { ...options, headers });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `Xatolik (${res.status})`);
  }
  return data;
}

export function formatUZS(amount) {
  const num = Number(amount || 0);
  return num.toLocaleString('uz-UZ').replace(/,/g, ' ') + " so'm";
}

export const ROLES = [
  { id: 'xaridor', label: 'Xaridor', icon: '🛍️', desc: 'Qidirish, xarid qilish, baho qoldirish' },
  { id: 'sotuvchi', label: 'Sotuvchi', icon: '🏪', desc: 'Mahsulot joylash, narx va savdo boshqaruvi' },
  { id: 'yetkazib_beruvchi', label: 'Yetkazib beruvchi', icon: '🚚', desc: 'Buyurtmani qabul qilish va yetkazish' },
  { id: 'nazoratchi', label: 'Nazoratchi', icon: '🛡️', desc: 'Sifat, sotuvchi va shikoyatlar nazorati' },
  { id: 'texnik_yordam', label: 'Texnik yordam', icon: '🎧', desc: 'Foydalanuvchilarga yordam berish' },
  { id: 'administrator', label: 'Administrator', icon: '👑', desc: 'Platforma, foydalanuvchilar va xavfsizlik' }
];

export function roleLabel(roleId) {
  const found = ROLES.find((r) => r.id === roleId);
  return found ? `${found.icon} ${found.label}` : roleId;
}
