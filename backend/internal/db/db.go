package db

import (
	"database/sql"
	"fmt"
	"time"

	"smart-savdo/backend/internal/auth"
	"smart-savdo/backend/internal/models"

	_ "modernc.org/sqlite"
)

// Open initializes the SQLite connection, creates tables, and seeds initial demo data if empty.
func Open(dsn string) (*sql.DB, error) {
	database, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlite ochishda xato: %w", err)
	}
	database.SetMaxOpenConns(1)

	if _, err := database.Exec(`PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL;`); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("sqlite pragma xatosi: %w", err)
	}

	if err := migrate(database); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("migratsiya xatosi: %w", err)
	}

	if err := seed(database); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("boshlang'ich ma'lumotlarni yozishda xato: %w", err)
	}

	return database, nil
}

func migrate(database *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		phone TEXT NOT NULL,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'faol',
		city TEXT NOT NULL DEFAULT 'Toshkent',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS stores (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		seller_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		category TEXT NOT NULL,
		address TEXT NOT NULL,
		city TEXT NOT NULL,
		distance_km REAL NOT NULL DEFAULT 1.0,
		working_hours TEXT NOT NULL,
		phone TEXT NOT NULL,
		rating REAL NOT NULL DEFAULT 4.8,
		is_verified INTEGER NOT NULL DEFAULT 1,
		FOREIGN KEY (seller_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		seller_id INTEGER NOT NULL,
		store_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		category TEXT NOT NULL,
		tags TEXT NOT NULL DEFAULT '',
		price INTEGER NOT NULL,
		stock INTEGER NOT NULL DEFAULT 10,
		warranty_months INTEGER NOT NULL DEFAULT 12,
		image_emoji TEXT NOT NULL DEFAULT '📦',
		quality_status TEXT NOT NULL DEFAULT 'tekshiruvda',
		quality_score INTEGER NOT NULL DEFAULT 80,
		inspector_note TEXT NOT NULL DEFAULT '',
		rating REAL NOT NULL DEFAULT 4.5,
		review_count INTEGER NOT NULL DEFAULT 0,
		is_recommended INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (seller_id) REFERENCES users(id),
		FOREIGN KEY (store_id) REFERENCES stores(id)
	);

	CREATE TABLE IF NOT EXISTS orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		buyer_id INTEGER NOT NULL,
		seller_id INTEGER NOT NULL,
		courier_id INTEGER,
		status TEXT NOT NULL DEFAULT 'yangi',
		total_amount INTEGER NOT NULL,
		delivery_address TEXT NOT NULL,
		payment_method TEXT NOT NULL DEFAULT 'Karta',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (buyer_id) REFERENCES users(id),
		FOREIGN KEY (seller_id) REFERENCES users(id),
		FOREIGN KEY (courier_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS order_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		order_id INTEGER NOT NULL,
		product_id INTEGER NOT NULL,
		product_title TEXT NOT NULL,
		quantity INTEGER NOT NULL,
		unit_price INTEGER NOT NULL,
		FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE,
		FOREIGN KEY (product_id) REFERENCES products(id)
	);

	CREATE TABLE IF NOT EXISTS reviews (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		product_id INTEGER NOT NULL,
		buyer_id INTEGER NOT NULL,
		buyer_name TEXT NOT NULL,
		rating INTEGER NOT NULL,
		comment TEXT NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE,
		FOREIGN KEY (buyer_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS warranties (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		order_id INTEGER NOT NULL,
		product_id INTEGER NOT NULL,
		product_title TEXT NOT NULL,
		buyer_id INTEGER NOT NULL,
		serial_code TEXT NOT NULL UNIQUE,
		status TEXT NOT NULL DEFAULT 'faol',
		claim_reason TEXT NOT NULL DEFAULT '',
		valid_until DATETIME NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (order_id) REFERENCES orders(id),
		FOREIGN KEY (product_id) REFERENCES products(id),
		FOREIGN KEY (buyer_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS product_lifecycle (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		product_id INTEGER NOT NULL,
		product_title TEXT NOT NULL,
		buyer_id INTEGER NOT NULL,
		stage TEXT NOT NULL,
		condition TEXT NOT NULL,
		note TEXT NOT NULL DEFAULT '',
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (product_id) REFERENCES products(id),
		FOREIGN KEY (buyer_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS complaints (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		order_id INTEGER,
		product_id INTEGER,
		reporter_id INTEGER NOT NULL,
		subject TEXT NOT NULL,
		description TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'ochiq',
		resolution TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (reporter_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS fraud_alerts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		target_type TEXT NOT NULL,
		target_id INTEGER NOT NULL,
		severity TEXT NOT NULL,
		reason TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'ochiq',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS support_tickets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		category TEXT NOT NULL,
		issue TEXT NOT NULL,
		auto_solution TEXT NOT NULL,
		assigned_role TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'avtomatik_yechim',
		support_reply TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS store_messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		store_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		user_name TEXT NOT NULL,
		message TEXT NOT NULL,
		reply TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (store_id) REFERENCES stores(id),
		FOREIGN KEY (user_id) REFERENCES users(id)
	);`

	_, err := database.Exec(schema)
	return err
}

func seed(database *sql.DB) error {
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	demoPass := auth.HashPassword("123456")

	users := []struct {
		name, email, phone, role, city string
	}{
		{"Azizbek Karimov", "admin@smartsavdo.uz", "+998901000001", models.RoleAdmin, "Toshkent"},
		{"Dilnoza Rahimova", "xaridor@smartsavdo.uz", "+998901000002", models.RoleBuyer, "Toshkent"},
		{"Jamshid Tursunov", "sotuvchi@smartsavdo.uz", "+998901000003", models.RoleSeller, "Toshkent"},
		{"Sardor Alimov", "yetkazuvchi@smartsavdo.uz", "+998901000004", models.RoleCourier, "Toshkent"},
		{"Malika Saidova", "nazoratchi@smartsavdo.uz", "+998901000005", models.RoleInspector, "Toshkent"},
		{"Bobur Niyozov", "yordam@smartsavdo.uz", "+998901000006", models.RoleSupport, "Toshkent"},
	}

	userIDs := make(map[string]int64)
	for _, u := range users {
		res, err := database.Exec(
			`INSERT INTO users (name, email, phone, password_hash, role, status, city) VALUES (?, ?, ?, ?, ?, 'faol', ?)`,
			u.name, u.email, u.phone, demoPass, u.role, u.city,
		)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		userIDs[u.role] = id
	}

	sellerID := userIDs[models.RoleSeller]
	buyerID := userIDs[models.RoleBuyer]
	courierID := userIDs[models.RoleCourier]

	stores := []struct {
		name, category, address, hours, phone string
		dist, rating                          float64
	}{
		{"TexnoMarkaz Chilonzor", "Elektronika", "Chilonzor 9-kvartal, 14-uy", "09:00 - 21:00", "+998712001122", 0.8, 4.9},
		{"UyJixoz Plus", "Uy texnikasi", "Amir Temur shoh ko'chasi, 45", "10:00 - 20:00", "+998712003344", 1.6, 4.7},
		{"EcoStyle Market", "Kiyim va aksessuar", "Beruniy ko'chasi, 22", "09:30 - 21:30", "+998712005566", 2.3, 4.8},
		{"SportPro Toshkent", "Sport va salomatlik", "Yunusobod 4-mavze, 8", "08:00 - 22:00", "+998712007788", 3.1, 4.6},
	}

	storeIDs := make([]int64, 0, len(stores))
	for _, s := range stores {
		res, err := database.Exec(
			`INSERT INTO stores (seller_id, name, category, address, city, distance_km, working_hours, phone, rating, is_verified)
			 VALUES (?, ?, ?, ?, 'Toshkent', ?, ?, ?, ?, 1)`,
			sellerID, s.name, s.category, s.address, s.dist, s.hours, s.phone, s.rating,
		)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		storeIDs = append(storeIDs, id)
	}

	products := []struct {
		storeIdx, warranty, stock, qScore, rec int
		price                                  int64
		rating                                 float64
		title, desc, cat, tags, emoji, qStatus string
	}{
		{0, 12, 15, 96, 1, 4250000, 4.9, "Smartfon Nova X12 256GB", "AMOLED 120Hz ekran, 50MP kamera va tezkor quvvatlash.", "Elektronika", "telefon smartfon android kamera 5g", "📱", "tasdiqlangan"},
		{0, 24, 8, 94, 1, 8900000, 4.8, "Ultrabook AirPro 14\"", "Yengil alyuminiy korpus, 16GB RAM, 512GB SSD, dasturlash va ish uchun.", "Elektronika", "noutbuk laptop kompyuter ssd ish", "💻", "tasdiqlangan"},
		{0, 12, 24, 92, 1, 680000, 4.7, "Simsiz Quloqchin SoundWave Pro", "Faol shovqinni bostirish (ANC) va 36 soat batareya.", "Elektronika", "naushnik quloqchin audio bluetooth", "🎧", "tasdiqlangan"},
		{0, 12, 18, 91, 1, 1450000, 4.8, "Aqlli Soat PulseFit 3", "Yurak urishi, uyqu tahlili va NFC to'lov funksiyasi.", "Aksessuarlar", "soat smartwatch fitness sport", "⌚", "tasdiqlangan"},
		{1, 24, 6, 95, 1, 3600000, 4.9, "Aqlli Robot Changyutgich CleanBot", "Lidar xaritasi, ilova va ovoz orqali boshqaruv.", "Uy texnikasi", "changyutgich uy tozalash robot", "🤖", "tasdiqlangan"},
		{1, 12, 12, 89, 0, 1190000, 4.6, "Qahva Tayyorlagich Barista Mini", "Avtomatik espresso va kapuchino tayyorlash tizimi.", "Uy texnikasi", "qahva kofe oshxona texnika", "☕", "tasdiqlangan"},
		{2, 6, 30, 88, 1, 490000, 4.7, "Minimalistik Ryukzak Urban Blue", "Suv o'tkazmaydigan mato, 15.6\" noutbuk bo'limi bilan.", "Kiyim va aksessuar", "ryukzak sumka shahar sayohat", "🎒", "tasdiqlangan"},
		{2, 3, 20, 86, 0, 740000, 4.5, "Yugurish Krossovkasi AeroStep", "Yengil taglik va nafas oluvchi to'rli material.", "Sport va salomatlik", "krossovka oyoq kiyim sport yugurish", "👟", "tasdiqlangan"},
		{3, 12, 9, 90, 1, 2150000, 4.8, "Aqlli Velotrenajyor HomeRide", "Bluetooth sensor va xaridlar tahlili ilovasiga ulanadi.", "Sport va salomatlik", "sport trenajyor velosiped fitness", "🚴", "tasdiqlangan"},
		{0, 12, 11, 74, 0, 520000, 4.3, "Tezkor PowerBank 30000mAh", "65W PD chiqish, bir vaqtda 3 ta qurilmani quvvatlaydi.", "Aksessuarlar", "zaryadka batareya powerbank usb", "🔋", "tekshiruvda"},
	}

	productIDs := make([]int64, 0, len(products))
	for _, p := range products {
		res, err := database.Exec(
			`INSERT INTO products (seller_id, store_id, title, description, category, tags, price, stock, warranty_months, image_emoji, quality_status, quality_score, rating, review_count, is_recommended)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?)`,
			sellerID, storeIDs[p.storeIdx], p.title, p.desc, p.cat, p.tags, p.price, p.stock, p.warranty, p.emoji, p.qStatus, p.qScore, p.rating, p.rec,
		)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		productIDs = append(productIDs, id)
	}

	// Seed one delivered order so buyer immediately sees order history, warranty, lifecycle, and analytics.
	orderRes, err := database.Exec(
		`INSERT INTO orders (buyer_id, seller_id, courier_id, status, total_amount, delivery_address, payment_method)
		 VALUES (?, ?, ?, 'yetkazildi', ?, 'Toshkent, Chilonzor 5-kvartal, 12-uy', 'Uzcard / Humo')`,
		buyerID, sellerID, courierID, 4930000,
	)
	if err != nil {
		return err
	}
	orderID, _ := orderRes.LastInsertId()

	if _, err := database.Exec(
		`INSERT INTO order_items (order_id, product_id, product_title, quantity, unit_price) VALUES (?, ?, ?, 1, ?), (?, ?, ?, 1, ?)`,
		orderID, productIDs[0], "Smartfon Nova X12 256GB", 4250000,
		orderID, productIDs[2], "Simsiz Quloqchin SoundWave Pro", 680000,
	); err != nil {
		return err
	}

	// Seed an active order for Courier & Seller dashboards.
	order2Res, err := database.Exec(
		`INSERT INTO orders (buyer_id, seller_id, status, total_amount, delivery_address, payment_method)
		 VALUES (?, ?, 'qabul_qilindi', ?, 'Toshkent, Mirzo Ulugbek tumani, 19-uy', 'Naqd')`,
		buyerID, sellerID, 1450000,
	)
	if err != nil {
		return err
	}
	order2ID, _ := order2Res.LastInsertId()
	if _, err := database.Exec(
		`INSERT INTO order_items (order_id, product_id, product_title, quantity, unit_price) VALUES (?, ?, ?, 1, ?)`,
		order2ID, productIDs[3], "Aqlli Soat PulseFit 3", 1450000,
	); err != nil {
		return err
	}

	if _, err := database.Exec(
		`INSERT INTO reviews (product_id, buyer_id, buyer_name, rating, comment) VALUES (?, ?, 'Dilnoza Rahimova', 5, 'Sifati juda a''lo, kafolat hujjati ilovada darhol chiqdi!')`,
		productIDs[0], buyerID,
	); err != nil {
		return err
	}

	validUntil := time.Now().AddDate(1, 0, 0)
	if _, err := database.Exec(
		`INSERT INTO warranties (order_id, product_id, product_title, buyer_id, serial_code, status, valid_until)
		 VALUES (?, ?, 'Smartfon Nova X12 256GB', ?, 'SS-WRN-2026-0001', 'faol', ?)`,
		orderID, productIDs[0], buyerID, validUntil,
	); err != nil {
		return err
	}

	if _, err := database.Exec(
		`INSERT INTO product_lifecycle (product_id, product_title, buyer_id, stage, condition, note)
		 VALUES (?, 'Smartfon Nova X12 256GB', ?, 'foydalanilmoqda', 'A''lo', 'Kundalik foydalanishda, batareya salomatligi 100%')`,
		productIDs[0], buyerID,
	); err != nil {
		return err
	}

	if _, err := database.Exec(
		`INSERT INTO complaints (order_id, product_id, reporter_id, subject, description, status)
		 VALUES (?, ?, ?, 'Qadoqlash bo''yicha izoh', 'Quti burchagi biroz ezilgan ekan, lekin qurilma butun.', 'ochiq')`,
		orderID, productIDs[2], buyerID,
	); err != nil {
		return err
	}

	if _, err := database.Exec(
		`INSERT INTO fraud_alerts (target_type, target_id, severity, reason, status)
		 VALUES ('product', ?, 'orta', 'Yangi mahsulot sifat tekshiruvidan o''tmagan va narx o''zgarishi kuzatilgan.', 'ochiq')`,
		productIDs[9],
	); err != nil {
		return err
	}

	if _, err := database.Exec(
		`INSERT INTO support_tickets (user_id, category, issue, auto_solution, assigned_role, status)
		 VALUES (?, 'kafolat', 'Kafolat talonini qayerdan yuklab olsam bo''ladi?', 'Buyurtmalar -> Aqlli kafolat bo''limidan raqamli seriya kodi bilan ko''rishingiz mumkin.', 'texnik_yordam', 'avtomatik_yechim')`,
		buyerID,
	); err != nil {
		return err
	}

	return nil
}
