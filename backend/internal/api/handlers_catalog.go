package api

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"smart-savdo/backend/internal/auth"
	"smart-savdo/backend/internal/models"
	"smart-savdo/backend/internal/smart"
)

func (s *Server) fetchAllProducts(includeUnverified bool) ([]models.Product, error) {
	query := `
		SELECT p.id, p.seller_id, p.store_id, COALESCE(st.name, ''), p.title, p.description, p.category,
		       p.tags, p.price, p.stock, p.warranty_months, p.image_emoji, p.quality_status, p.quality_score,
		       p.inspector_note, p.rating, p.review_count, p.is_recommended, p.created_at
		FROM products p
		LEFT JOIN stores st ON st.id = p.store_id`
	if !includeUnverified {
		query += ` WHERE p.quality_status != 'rad_etilgan'`
	}
	query += ` ORDER BY p.is_recommended DESC, p.id DESC`

	rows, err := s.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Product
	for rows.Next() {
		var p models.Product
		var recInt int
		if err := rows.Scan(
			&p.ID, &p.SellerID, &p.StoreID, &p.StoreName, &p.Title, &p.Description, &p.Category,
			&p.Tags, &p.Price, &p.Stock, &p.WarrantyMonths, &p.ImageEmoji, &p.QualityStatus, &p.QualityScore,
			&p.InspectorNote, &p.Rating, &p.ReviewCount, &recInt, &p.CreatedAt,
		); err != nil {
			return nil, err
		}
		p.IsRecommended = recInt == 1
		list = append(list, p)
	}
	return list, nil
}

func (s *Server) handleCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(`SELECT category, COUNT(*) FROM products WHERE quality_status != 'rad_etilgan' GROUP BY category ORDER BY COUNT(*) DESC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Kategoriyalarni olishda xato")
		return
	}
	defer rows.Close()

	type catItem struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	var cats []catItem
	for rows.Next() {
		var c catItem
		if err := rows.Scan(&c.Name, &c.Count); err == nil {
			cats = append(cats, c)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": cats})
}

func (s *Server) handleListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	category := r.URL.Query().Get("category")
	maxPrice, _ := strconv.ParseInt(r.URL.Query().Get("max_price"), 10, 64)
	recommendedOnly := r.URL.Query().Get("recommended") == "1"
	sellerOnly := r.URL.Query().Get("mine") == "1"

	includeUnverified := sellerOnly
	all, err := s.fetchAllProducts(includeUnverified)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Mahsulotlarni yuklashda xato")
		return
	}

	if sellerOnly {
		if u, err := s.authenticateRequest(r); err == nil {
			var mine []models.Product
			for _, p := range all {
				if p.SellerID == u.ID {
					mine = append(mine, p)
				}
			}
			all = mine
		}
	}

	filtered := smart.SearchAndScoreProducts(all, q, category, maxPrice)
	if recommendedOnly {
		var rec []models.Product
		for _, p := range filtered {
			if p.IsRecommended {
				rec = append(rec, p)
			}
		}
		filtered = rec
	}

	if filtered == nil {
		filtered = []models.Product{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"products": filtered})
}

func (s *Server) handleGetProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri mahsulot ID")
		return
	}

	var p models.Product
	var recInt int
	err = s.DB.QueryRow(`
		SELECT p.id, p.seller_id, p.store_id, COALESCE(st.name, ''), p.title, p.description, p.category,
		       p.tags, p.price, p.stock, p.warranty_months, p.image_emoji, p.quality_status, p.quality_score,
		       p.inspector_note, p.rating, p.review_count, p.is_recommended, p.created_at
		FROM products p
		LEFT JOIN stores st ON st.id = p.store_id
		WHERE p.id = ?`, id,
	).Scan(
		&p.ID, &p.SellerID, &p.StoreID, &p.StoreName, &p.Title, &p.Description, &p.Category,
		&p.Tags, &p.Price, &p.Stock, &p.WarrantyMonths, &p.ImageEmoji, &p.QualityStatus, &p.QualityScore,
		&p.InspectorNote, &p.Rating, &p.ReviewCount, &recInt, &p.CreatedAt,
	)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Mahsulot topilmadi")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Mahsulotni olishda xato")
		return
	}
	p.IsRecommended = recInt == 1

	rows, err := s.DB.Query(`SELECT id, product_id, buyer_id, buyer_name, rating, comment, created_at FROM reviews WHERE product_id = ? ORDER BY id DESC`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Sharhlarni olishda xato")
		return
	}
	defer rows.Close()

	reviews := []models.Review{}
	for rows.Next() {
		var rev models.Review
		if err := rows.Scan(&rev.ID, &rev.ProductID, &rev.BuyerID, &rev.BuyerName, &rev.Rating, &rev.Comment, &rev.CreatedAt); err == nil {
			reviews = append(reviews, rev)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"product": p, "reviews": reviews})
}

type productInput struct {
	Title          string `json:"title"`
	Description    string `json:"description"`
	Category       string `json:"category"`
	Tags           string `json:"tags"`
	Price          int64  `json:"price"`
	Stock          int    `json:"stock"`
	WarrantyMonths int    `json:"warranty_months"`
	ImageEmoji     string `json:"image_emoji"`
}

func (s *Server) handleCreateProduct(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var req productInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri mahsulot ma'lumotlari")
		return
	}
	if strings.TrimSpace(req.Title) == "" || req.Price <= 0 || strings.TrimSpace(req.Category) == "" {
		writeError(w, http.StatusBadRequest, "Nom, kategoriya va musbat narx kiriting")
		return
	}
	if req.Stock <= 0 {
		req.Stock = 10
	}
	if req.WarrantyMonths <= 0 {
		req.WarrantyMonths = 12
	}
	if req.ImageEmoji == "" {
		req.ImageEmoji = "📦"
	}

	var storeID int64
	err := s.DB.QueryRow(`SELECT id FROM stores WHERE seller_id = ? ORDER BY id ASC LIMIT 1`, u.ID).Scan(&storeID)
	if err == sql.ErrNoRows {
		res, sErr := s.DB.Exec(
			`INSERT INTO stores (seller_id, name, category, address, city, distance_km, working_hours, phone, rating, is_verified)
			 VALUES (?, ?, ?, 'Markaziy ko''cha, 1', ?, 1.2, '09:00 - 20:00', ?, 4.8, 1)`,
			u.ID, u.Name+" Do'koni", req.Category, u.City, u.Phone,
		)
		if sErr != nil {
			writeError(w, http.StatusInternalServerError, "Do'kon yaratishda xato")
			return
		}
		storeID, _ = res.LastInsertId()
	}

	candidate := models.Product{Price: req.Price, QualityScore: 82}
	flagged, severity, reason := smart.EvaluateProductFraud(candidate)
	qStatus := "tasdiqlangan"
	if flagged {
		qStatus = "tekshiruvda"
	}

	res, err := s.DB.Exec(
		`INSERT INTO products (seller_id, store_id, title, description, category, tags, price, stock, warranty_months, image_emoji, quality_status, quality_score, is_recommended)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 82, 1)`,
		u.ID, storeID, strings.TrimSpace(req.Title), strings.TrimSpace(req.Description), strings.TrimSpace(req.Category),
		strings.TrimSpace(req.Tags), req.Price, req.Stock, req.WarrantyMonths, req.ImageEmoji, qStatus,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Mahsulot qo'shishda xato")
		return
	}
	pid, _ := res.LastInsertId()

	if flagged {
		_, _ = s.DB.Exec(
			`INSERT INTO fraud_alerts (target_type, target_id, severity, reason, status) VALUES ('product', ?, ?, ?, 'ochiq')`,
			pid, severity, reason,
		)
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":             pid,
		"quality_status": qStatus,
		"fraud_flagged":  flagged,
	})
}

func (s *Server) handleUpdateProduct(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri ID")
		return
	}
	var ownerID int64
	if err := s.DB.QueryRow(`SELECT seller_id FROM products WHERE id = ?`, id).Scan(&ownerID); err != nil {
		writeError(w, http.StatusNotFound, "Mahsulot topilmadi")
		return
	}
	if u.Role != models.RoleAdmin && ownerID != u.ID {
		writeError(w, http.StatusForbidden, "Faqat o'z mahsulotingizni tahrirlashingiz mumkin")
		return
	}

	var req productInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri ma'lumot")
		return
	}
	if req.Price <= 0 {
		writeError(w, http.StatusBadRequest, "Narx musbat bo'lishi kerak")
		return
	}
	_, err = s.DB.Exec(
		`UPDATE products SET title = COALESCE(NULLIF(?, ''), title), description = COALESCE(NULLIF(?, ''), description),
		 price = ?, stock = CASE WHEN ? > 0 THEN ? ELSE stock END WHERE id = ?`,
		strings.TrimSpace(req.Title), strings.TrimSpace(req.Description), req.Price, req.Stock, req.Stock, id,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Yangilashda xato")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "yangilandi"})
}

func (s *Server) handleDeleteProduct(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri ID")
		return
	}
	var ownerID int64
	if err := s.DB.QueryRow(`SELECT seller_id FROM products WHERE id = ?`, id).Scan(&ownerID); err != nil {
		writeError(w, http.StatusNotFound, "Mahsulot topilmadi")
		return
	}
	if u.Role != models.RoleAdmin && ownerID != u.ID {
		writeError(w, http.StatusForbidden, "Ruxsat yo'q")
		return
	}
	_, _ = s.DB.Exec(`DELETE FROM products WHERE id = ?`, id)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ochirildi"})
}

type reviewInput struct {
	Rating  int    `json:"rating"`
	Comment string `json:"comment"`
}

func (s *Server) handleCreateReview(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	pid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri mahsulot ID")
		return
	}
	var req reviewInput
	if err := decodeJSON(r, &req); err != nil || req.Rating < 1 || req.Rating > 5 {
		writeError(w, http.StatusBadRequest, "Baho 1 dan 5 gacha bo'lishi kerak")
		return
	}

	_, err = s.DB.Exec(
		`INSERT INTO reviews (product_id, buyer_id, buyer_name, rating, comment) VALUES (?, ?, ?, ?, ?)`,
		pid, u.ID, u.Name, req.Rating, strings.TrimSpace(req.Comment),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Baho saqlashda xato")
		return
	}

	_, _ = s.DB.Exec(`
		UPDATE products
		SET rating = (SELECT ROUND(AVG(rating), 1) FROM reviews WHERE product_id = ?),
		    review_count = (SELECT COUNT(*) FROM reviews WHERE product_id = ?)
		WHERE id = ?`, pid, pid, pid)

	writeJSON(w, http.StatusCreated, map[string]string{"status": "saqlandi"})
}

func (s *Server) handleListStores(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(`
		SELECT id, seller_id, name, category, address, city, distance_km, working_hours, phone, rating, is_verified
		FROM stores ORDER BY distance_km ASC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Do'konlarni olishda xato")
		return
	}
	defer rows.Close()

	stores := []models.Store{}
	for rows.Next() {
		var st models.Store
		var ver int
		if err := rows.Scan(&st.ID, &st.SellerID, &st.Name, &st.Category, &st.Address, &st.City, &st.DistanceKm, &st.WorkingHrs, &st.Phone, &st.Rating, &ver); err == nil {
			st.IsVerified = ver == 1
			stores = append(stores, st)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"stores": stores})
}

func (s *Server) handleGetStoreMessages(w http.ResponseWriter, r *http.Request) {
	storeID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri do'kon ID")
		return
	}
	rows, err := s.DB.Query(
		`SELECT id, store_id, user_id, user_name, message, reply, created_at FROM store_messages WHERE store_id = ? ORDER BY id DESC`,
		storeID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Xabarlarni olishda xato")
		return
	}
	defer rows.Close()

	msgs := []models.StoreMessage{}
	for rows.Next() {
		var m models.StoreMessage
		if err := rows.Scan(&m.ID, &m.StoreID, &m.UserID, &m.UserName, &m.Message, &m.Reply, &m.CreatedAt); err == nil {
			msgs = append(msgs, m)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": msgs})
}

type storeContactInput struct {
	Message string `json:"message"`
}

func (s *Server) handleContactStore(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	storeID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri do'kon ID")
		return
	}
	var req storeContactInput
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Message) == "" {
		writeError(w, http.StatusBadRequest, "Xabar matnini kiriting")
		return
	}

	var storeName string
	if err := s.DB.QueryRow(`SELECT name FROM stores WHERE id = ?`, storeID).Scan(&storeName); err != nil {
		writeError(w, http.StatusNotFound, "Do'kon topilmadi")
		return
	}

	autoReply := storeName + " javobi: Murojaatingiz qabul qilindi! Ish vaqtimiz davomida mahsulotni do'kondan olib ketishingiz yoki kuryer orqali buyurtma qilishingiz mumkin."
	res, err := s.DB.Exec(
		`INSERT INTO store_messages (store_id, user_id, user_name, message, reply) VALUES (?, ?, ?, ?, ?)`,
		storeID, u.ID, u.Name, strings.TrimSpace(req.Message), autoReply,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Xabar yuborishda xato")
		return
	}
	mid, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, map[string]any{
		"id":    mid,
		"reply": autoReply,
	})
}
