# Smart Savdo

**Smart Savdo** — xaridor va sotuvchilar o‘rtasidagi savdo jarayonini takomillashtirishga qaratilgan, zamonaviy texnologiyalar va aqlli imkoniyatlarni birlashtiruvchi veb-platforma.

## Texnologik stek
- **Backend:** Go (`backend/`)
- **Frontend:** Svelte 5 + Vite (`frontend/`)
- **Ma’lumotlar bazasi:** SQLite (`modernc.org/sqlite`)

## Ishga tushirish

### 1. Backend (Go + SQLite)
> Talab: Go 1.22+ o‘rnatilgan bo‘lishi kerak.

```bash
cd backend
go mod tidy
go test ./...
go run ./cmd/server
```
Server `http://localhost:8080` da ishga tushadi va `smart_savdo.db` SQLite bazasini avtomatik yaratib, boshlang‘ich demo ma’lumotlar (6 ta rol va mahsulotlar) bilan to‘ldiradi.

### 2. Frontend (Svelte)
```bash
cd frontend
npm install
npm run dev
```
Frontend `http://localhost:5173` da ochiladi va `/api/*` so‘rovlarini avtomatik ravishda `http://localhost:8080` ga yo‘naltiradi.

> Agar `frontend/npm run build` bajarilgan bo‘lsa, Go backend `frontend/dist` papkasini ham to‘g‘ridan-to‘g‘ri `http://localhost:8080` dan ulashadi.

## Demo hisoblar (barcha parollar: `123456`)
- **Administrator:** `admin@smartsavdo.uz`
- **Xaridor:** `xaridor@smartsavdo.uz`
- **Sotuvchi:** `sotuvchi@smartsavdo.uz`
- **Yetkazib beruvchi:** `yetkazuvchi@smartsavdo.uz`
- **Nazoratchi:** `nazoratchi@smartsavdo.uz`
- **Texnik yordam:** `yordam@smartsavdo.uz`
