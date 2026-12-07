# Foydalanuvchi rollari

[SPEC.md](../SPEC.md) da **Smart Savdo** platformasi uchun 6 ta asosiy foydalanuvchi roli belgilangan.

---

## 1. Administrator
Platformaning bosh boshqaruvchisi.
- Platformani umumiy boshqaradi.
- Foydalanuvchilarni nazorat qiladi.
- Tizim xavfsizligini ta’minlaydi.

## 2. Xaridor
Platformaning asosiy iste’molchisi.
- Mahsulot qidiradi.
- Xarid qiladi.
- Buyurtma beradi.
- Mahsulot va xizmatlarga baho qoldiradi.

## 3. Sotuvchi
Mahsulot va takliflarni taqdim etuvchi tomon.
- Mahsulot joylashtiradi.
- Narx belgilaydi.
- Buyurtmani qabul qiladi.
- Savdolarni boshqaradi.

## 4. Yetkazib beruvchi
Logistika va yetkazib berish ijrochisi.
- Buyurtmalarni qabul qiladi.
- Buyurtmani xaridorga yetkazadi.

## 5. Nazoratchi
Sifat va halollik nazorati mas’uli.
- Mahsulot sifatini tekshiradi.
- Sotuvchilar faoliyatini tekshiradi.
- Xaridorlarning shikoyatini tekshiradi.

## 6. Texnik yordam xodimi
Foydalanuvchilarni qo‘llab-quvvatlash mutaxassisi.
- Foydalanuvchilarga platformadan foydalanishga yordam beradi.

---

## Rollar bo‘yicha vakolat matritsasi

| Vazifa / Jarayon | Admin | Xaridor | Sotuvchi | Yetkazib beruvchi | Nazoratchi | Texnik yordam |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| Platforma va xavfsizlikni boshqarish | ✅ | — | — | — | — | — |
| Foydalanuvchilarni nazorat qilish | ✅ | — | — | — | — | — |
| Mahsulot qidirish va xarid qilish | — | ✅ | — | — | — | — |
| Buyurtma berish va baho qoldirish | — | ✅ | — | — | — | — |
| Mahsulot joylash va narx belgilash | — | — | ✅ | — | — | — |
| Buyurtmani qabul qilish va savdoni boshqarish | — | — | ✅ | — | — | — |
| Buyurtmani qabul qilish va yetkazish | — | — | — | ✅ | — | — |
| Sifat, sotuvchi va shikoyatlarni tekshirish | — | — | — | — | ✅ | — |
| Foydalanuvchilarga texnik ko‘mak berish | — | — | — | — | — | ✅ |

---

## Buyurtma hayotiy sikli (Rollar o‘zaro aloqasi)

```mermaid
sequenceDiagram
    participant X as Xaridor
    participant S as Sotuvchi
    participant Y as Yetkazib beruvchi
    participant N as Nazoratchi

    X->>S: Mahsulot tanlaydi va buyurtma beradi
    S->>S: Buyurtmani qabul qiladi va tayyorlaydi
    S->>Y: Buyurtmani topshiradi
    Y->>X: Buyurtmani xaridorga yetkazadi
    X->>S: Baho qoldiradi
    opt Shikoyat yoki sifat tekshiruvi bo'lsa
        X->>N: Shikoyat yuboradi
        N->>S: Mahsulot sifati va faoliyatni tekshiradi
    end
```
