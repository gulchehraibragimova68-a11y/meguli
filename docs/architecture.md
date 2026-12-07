# Texnik arxitektura

Ushbu hujjat [SPEC.md](../SPEC.md) da ko‘rsatilgan texnologiyalar asosida **Smart Savdo** tizimining arxitektura rejasini tavsiflaydi.

> **Eslatma:** Hozircha repozitoriyda faqat spetsifikatsiya va hujjatlar mavjud; quyidagi papka tuzilmasi va qatlamlar bo‘linishi loyihani boshlash uchun tavsiya etiladigan tuzilma hisoblanadi.

---

## Tanlangan texnologik stek

[SPEC.md](../SPEC.md) ga muvofiq quyidagi texnologiyalar belgilangan:

| Qatlam | Texnologiya | Vazifasi |
| :--- | :--- | :--- |
| **Backend** | **Go** | REST/JSON API, biznes mantiq, autentifikatsiya, rollar nazorati, aqlli modullar bilan integratsiya |
| **Frontend** | **Svelte** | Zamonaviy va minimalistik foydalanuvchi interfeysi, tezkor SPA/komponentlar |
| **Ma’lumotlar bazasi** | **SQLite** | Foydalanuvchilar, mahsulotlar, buyurtmalar, kafolatlar, shikoyatlar va tahlil ma’lumotlarini saqlash |

---

## Tizim komponentlari arxitekturasi

```mermaid
flowchart TB
    subgraph Client["Frontend (Svelte)"]
        UI[Bosh sahifa · Kategoriyalar · Savat · Buyurtmalar · Profil]
        AI_UI[Aqlli yordamchi & Ovozli yordamchi UI]
    end

    subgraph Server["Backend (Go)"]
        Auth[Autentifikatsiya va Rollar RBAC]
        Catalog[Mahsulotlar, Kategoriyalar & Qidiruv]
        Orders[Buyurtmalar, Savat & Yetkazib berish]
        Quality[Sifat nazorati, Shikoyatlar & Anti-fraud]
        Warranty[Aqlli kafolat & Keyingi taqdir]
        Analytics[Xaridlar tahlili & Mahalliy do'konlar]
    end

    subgraph Storage["Ma'lumotlar qatlami"]
        DB[(SQLite)]
    end

    UI --> Server
    AI_UI --> Server
    Auth --> DB
    Catalog --> DB
    Orders --> DB
    Quality --> DB
    Warranty --> DB
    Analytics --> DB
```

---

## Tavsiya etiladigan loyiha tuzilmasi

Loyiha rivojlanishini boshlashda quyidagi monorepo tuzilmasidan foydalanish mumkin:

```text
loyiham/
├── SPEC.md                 # Asosiy loyiha spetsifikatsiyasi
├── docs/                   # Loyiha hujjatlari
├── backend/                # Go backend ilovasi
│   ├── cmd/server/         # Kirish nuqtasi (main.go)
│   ├── internal/
│   │   ├── auth/           # 6 ta rol asosida ruxsatlar (RBAC)
│   │   ├── products/       # Mahsulotlar va aqlli qidiruv
│   │   ├── orders/         # Buyurtmalar va yetkazib berish
│   │   ├── quality/        # Sifat nazorati, shikoyatlar, anti-fraud
│   │   ├── warranty/       # Aqlli kafolat va keyingi taqdir
│   │   └── db/             # SQLite ulanishi va migratsiyalar
│   └── go.mod
└── frontend/               # Svelte frontend ilovasi
    ├── src/
    │   ├── components/     # Tugmalar, mahsulot kartochkalari, menyu
    │   ├── routes/         # Bosh sahifa, kategoriyalar, savat, buyurtmalar, profil
    │   └── lib/            # API mijozi va holat boshqaruvi
    └── package.json
```

---

## Asosiy ma’lumotlar obyektlari (Konseptual model)

`SPEC.md` dagi rollar va imkoniyatlardan kelib chiqib, SQLite bazasida quyidagi asosiy jadvallar/obyektlar zarur bo‘ladi:

- `users` — barcha 6 ta roldagi foydalanuvchilar (`administrator`, `xaridor`, `sotuvchi`, `yetkazib_beruvchi`, `nazoratchi`, `texnik_yordam`)
- `stores` — mahalliy do‘konlar va joylashuv ma’lumotlari
- `products` — mahsulotlar, narxlar, kategoriyalar va sifat holati
- `orders` & `order_items` — buyurtmalar va yetkazib berish holatlari
- `reviews` — xaridorlar qoldirgan baholar
- `warranties` — aqlli kafolat yozuvlari va mahsulotning keyingi taqdiri ma’lumotlari
- `complaints` — xaridor shikoyatlari va nazoratchi tekshiruvi natijalari
- `support_tickets` — texnik yordam va aqlli muammoni hal qilish murojaatlari
