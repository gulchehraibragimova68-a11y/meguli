# Smart Savdo — Hujjatlar (Documentation)

**Smart Savdo** — xaridor va sotuvchilar o‘rtasidagi savdo jarayonini takomillashtirishga qaratilgan, zamonaviy texnologiyalar va noodatiy imkoniyatlarni birlashtiruvchi veb-platforma.

> Ushbu hujjatlar to‘plami [SPEC.md](../SPEC.md) faylidagi spetsifikatsiya asosida tuzilgan.

---

## Hujjatlar mundarijasi

| Hujjat | Tavsif |
| :--- | :--- |
| [Imkoniyatlar (Features)](./features.md) | Platformaning 10 ta asosiy imkoniyati va ularning vazifalari |
| [Foydalanuvchi rollari (Roles)](./roles.md) | 6 ta rol, ularning majburiyatlari va vakolatlari |
| [Texnik arxitektura (Architecture)](./architecture.md) | Texnologik stek (`Go`, `Svelte`, `SQLite`) va tizim tuzilmasi |
| [Dizayn tizimi (Design System)](./design-system.md) | Sahifa tuzilishi, ranglar palitrasi va UI/UX qoidalari |

---

## Loyiha haqida qisqacha

- **Nomi:** Smart Savdo
- **Asosiy maqsad:**
  1. Xaridor va sotuvchilar o‘rtasida savdo jarayonini takomillashtirish.
  2. Zamonaviy texnologiyalar va noodatiy (aqlli) imkoniyatlarni yagona veb-saytda birlashtirish.
- **Texnologik asos:**
  - **Backend:** Go
  - **Frontend:** Svelte
  - **Ma’lumotlar bazasi:** SQLite

## Tizimning umumiy ko‘rinishi

```mermaid
flowchart LR
    U[Foydalanuvchilar<br/>Xaridor · Sotuvchi · Yetkazib beruvchi<br/>Nazoratchi · Texnik yordam · Admin]
    FE[Frontend<br/>Svelte UI]
    BE[Backend API<br/>Go]
    DB[(Ma'lumotlar bazasi<br/>SQLite)]

    U <--> FE
    FE <--> BE
    BE <--> DB
```
