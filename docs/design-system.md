# Dizayn tizimi va UI/UX spetsifikatsiyasi

Ushbu hujjat [SPEC.md](../SPEC.md) dagi **# dizyni** va **# dizayn uslubi** bo‘limlari asosida yaratilgan.

---

## Umumiy uslub

- **Umumiy ko‘rinish:** Zamonaviy va minimalistik.
- **Tugmalar:** Yumaloq burchakli (`border-radius` yumshoq va silliq).
- **Mahsulotlar:** Chiroyli kartochkalar ko‘rinishida.

---

## Ranglar palitrasi

| Rol | Rang nomi | Tavsif / Qo‘llanilishi |
| :--- | :--- | :--- |
| **Asosiy rang** | **To‘q ko‘k** | Brend rangi, sarlavhalar, asosiy harakat tugmalari (CTA), faol menyu elementi |
| **Qo‘shimcha rang 1** | **Oq** | Asosiy fon, mahsulot kartochkalari foni, matn kontrastlari |
| **Qo‘shimcha rang 2** | **Moviy** | Ikkilamchi tugmalar, aksentlar, badge va yordamchi elementlar |

---

## Bosh sahifa tuzilishi (Layout)

`SPEC.md` da belgilangan elementlar joylashuvi yuqoridan pastga quyidagi tartibda tashkil etiladi:

```text
+-----------------------------------------------+
|  [ Smart Savdo logotipi ]                     |
+-----------------------------------------------+
|  [ Mahsulot qidirish oynasi              🔍 ] |
+-----------------------------------------------+
|  Kategoriyalar bo'limi                        |
|  [Kat 1]  [Kat 2]  [Kat 3]  [Kat 4]           |
+-----------------------------------------------+
|  Tavsiya etilgan mahsulotlar                  |
|  +---------------+   +---------------+        |
|  |  Kartochka 1  |   |  Kartochka 2  |        |
|  +---------------+   +---------------+        |
+-----------------------------------------------+
|  Yaqin atrofdagi do'konlar                    |
|  [Do'kon A]  [Do'kon B]                       |
+-----------------------------------------------+
|                        ( Aqlli yordamchi ✨ ) |
+-----------------------------------------------+
| Bosh sahifa | Kategoriyalar | Savat | Buyurtmalar | Profil |
+-----------------------------------------------+
```

---

## Sahifa elementlari tafsiloti

1. **Yuqori qism (Header):**
   - **Smart Savdo** logotipi.
   - **Mahsulot qidirish oynasi** (aqlli qidiruv va ovozli yordamchi bilan integratsiya uchun qulay joylashuv).
2. **Kategoriyalar bo‘limi:**
   - Mahsulot turlari bo‘yicha tezkor filtrlash.
3. **Tavsiya etilgan mahsulotlar:**
   - Zamonaviy, minimalistik va chiroyli mahsulot kartochkalarida ko‘rsatiladi.
4. **Yaqin atrofdagi do‘konlar:**
   - Mahalliy do‘konlar bilan bog‘lanish imkoniyatini ta’minlovchi blok.
5. **Aqlli yordamchi tugmasi:**
   - Foydalanuvchi istalgan vaqtda shaxsiy xarid yordamchisi, ovozli yordamchi yoki aqlli muammo yechish oynasini ochishi uchun ko‘rinadigan suzuvchi/ajratilgan yumaloq tugma.
6. **Pastki menyu (Bottom Navigation):**
   5 ta asosiy bo‘limdan iborat:
   - **Bosh sahifa**
   - **Kategoriyalar**
   - **Savat**
   - **Buyurtmalar**
   - **Profil**
