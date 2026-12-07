package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"smart-savdo/backend/internal/auth"
	"smart-savdo/backend/internal/models"
	"smart-savdo/backend/internal/smart"
)

func (s *Server) handleListOrders(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())

	baseQuery := `
		SELECT o.id, o.buyer_id, COALESCE(b.name, ''), o.seller_id, o.courier_id, COALESCE(c.name, ''),
		       o.status, o.total_amount, o.delivery_address, o.payment_method, o.created_at
		FROM orders o
		LEFT JOIN users b ON b.id = o.buyer_id
		LEFT JOIN users c ON c.id = o.courier_id`

	var args []any
	switch u.Role {
	case models.RoleBuyer:
		baseQuery += ` WHERE o.buyer_id = ?`
		args = append(args, u.ID)
	case models.RoleSeller:
		baseQuery += ` WHERE o.seller_id = ?`
		args = append(args, u.ID)
	case models.RoleCourier:
		baseQuery += ` WHERE o.status IN ('qabul_qilindi', 'yolda', 'yetkazildi')`
	}
	baseQuery += ` ORDER BY o.id DESC`

	rows, err := s.DB.Query(baseQuery, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Buyurtmalarni olishda xato")
		return
	}
	defer rows.Close()

	orders := []models.Order{}
	for rows.Next() {
		var o models.Order
		var courierID sql.NullInt64
		if err := rows.Scan(
			&o.ID, &o.BuyerID, &o.BuyerName, &o.SellerID, &courierID, &o.CourierName,
			&o.Status, &o.TotalAmount, &o.DeliveryAddress, &o.PaymentMethod, &o.CreatedAt,
		); err != nil {
			continue
		}
		if courierID.Valid {
			cid := courierID.Int64
			o.CourierID = &cid
		}
		o.Items = s.fetchOrderItems(o.ID)
		orders = append(orders, o)
	}

	writeJSON(w, http.StatusOK, map[string]any{"orders": orders})
}

func (s *Server) fetchOrderItems(orderID int64) []models.OrderItem {
	rows, err := s.DB.Query(
		`SELECT id, order_id, product_id, product_title, quantity, unit_price FROM order_items WHERE order_id = ?`,
		orderID,
	)
	if err != nil {
		return []models.OrderItem{}
	}
	defer rows.Close()

	items := []models.OrderItem{}
	for rows.Next() {
		var it models.OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.ProductID, &it.ProductTitle, &it.Quantity, &it.UnitPrice); err == nil {
			items = append(items, it)
		}
	}
	return items
}

type createOrderItemInput struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

type createOrderInput struct {
	Items           []createOrderItemInput `json:"items"`
	DeliveryAddress string                 `json:"delivery_address"`
	PaymentMethod   string                 `json:"payment_method"`
}

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var req createOrderInput
	if err := decodeJSON(r, &req); err != nil || len(req.Items) == 0 {
		writeError(w, http.StatusBadRequest, "Buyurtma uchun mahsulot tanlang")
		return
	}
	addr := strings.TrimSpace(req.DeliveryAddress)
	if addr == "" {
		addr = u.City + ", markaziy tuman"
	}
	pay := strings.TrimSpace(req.PaymentMethod)
	if pay == "" {
		pay = "Uzcard / Humo"
	}

	tx, err := s.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Tranzaksiya xatosi")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var totalAmount int64
	var totalQty int
	var sellerID int64
	resolvedItems := make([]models.OrderItem, 0, len(req.Items))

	for _, it := range req.Items {
		if it.Quantity <= 0 {
			writeError(w, http.StatusBadRequest, "Miqdor kamida 1 bo'lishi kerak")
			return
		}
		var title string
		var price int64
		var stock int
		var pSeller int64
		err := tx.QueryRow(`SELECT title, price, stock, seller_id FROM products WHERE id = ?`, it.ProductID).
			Scan(&title, &price, &stock, &pSeller)
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "Mahsulot topilmadi")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Mahsulotni tekshirishda xato")
			return
		}
		if stock < it.Quantity {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("'%s' omborda yetarli emas", title))
			return
		}
		if sellerID == 0 {
			sellerID = pSeller
		}
		if _, err := tx.Exec(`UPDATE products SET stock = stock - ? WHERE id = ?`, it.Quantity, it.ProductID); err != nil {
			writeError(w, http.StatusInternalServerError, "Ombor yangilashda xato")
			return
		}
		totalAmount += price * int64(it.Quantity)
		totalQty += it.Quantity
		resolvedItems = append(resolvedItems, models.OrderItem{
			ProductID:    it.ProductID,
			ProductTitle: title,
			Quantity:     it.Quantity,
			UnitPrice:    price,
		})
	}

	res, err := tx.Exec(
		`INSERT INTO orders (buyer_id, seller_id, status, total_amount, delivery_address, payment_method)
		 VALUES (?, ?, 'yangi', ?, ?, ?)`,
		u.ID, sellerID, totalAmount, addr, pay,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Buyurtma yaratishda xato")
		return
	}
	orderID, _ := res.LastInsertId()

	for _, item := range resolvedItems {
		if _, err := tx.Exec(
			`INSERT INTO order_items (order_id, product_id, product_title, quantity, unit_price) VALUES (?, ?, ?, ?, ?)`,
			orderID, item.ProductID, item.ProductTitle, item.Quantity, item.UnitPrice,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "Buyurtma bandlarini saqlashda xato")
			return
		}
	}

	if flagged, severity, reason := smart.EvaluateOrderFraud(totalAmount, totalQty); flagged {
		_, _ = tx.Exec(
			`INSERT INTO fraud_alerts (target_type, target_id, severity, reason, status) VALUES ('order', ?, ?, ?, 'ochiq')`,
			orderID, severity, reason,
		)
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Buyurtmani tasdiqlashda xato")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":           orderID,
		"status":       "yangi",
		"total_amount": totalAmount,
	})
}

type updateOrderStatusInput struct {
	Status string `json:"status"`
}

func (s *Server) handleUpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	orderID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri buyurtma ID")
		return
	}
	var req updateOrderStatusInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri ma'lumot")
		return
	}

	var buyerID, sellerID int64
	var currentStatus string
	err = s.DB.QueryRow(`SELECT buyer_id, seller_id, status FROM orders WHERE id = ?`, orderID).
		Scan(&buyerID, &sellerID, &currentStatus)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Buyurtma topilmadi")
		return
	}

	allowed := false
	switch u.Role {
	case models.RoleAdmin:
		allowed = true
	case models.RoleSeller:
		if sellerID == u.ID && (req.Status == "qabul_qilindi" || req.Status == "bekor_qilindi") {
			allowed = true
		}
	case models.RoleCourier:
		if req.Status == "yolda" || req.Status == "yetkazildi" {
			allowed = true
		}
	case models.RoleBuyer:
		if buyerID == u.ID && req.Status == "bekor_qilindi" && currentStatus == "yangi" {
			allowed = true
		}
	}
	if !allowed {
		writeError(w, http.StatusForbidden, "Ushbu holatga o'tkazish huquqingiz yo'q")
		return
	}

	if u.Role == models.RoleCourier {
		_, err = s.DB.Exec(`UPDATE orders SET status = ?, courier_id = ? WHERE id = ?`, req.Status, u.ID, orderID)
	} else {
		_, err = s.DB.Exec(`UPDATE orders SET status = ? WHERE id = ?`, req.Status, orderID)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Holatni yangilashda xato")
		return
	}

	// When an order is delivered, automatically issue Smart Warranties & Lifecycle records for its items.
	if req.Status == "yetkazildi" && currentStatus != "yetkazildi" {
		s.provisionPostPurchaseRecords(orderID, buyerID)
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": req.Status})
}

func (s *Server) provisionPostPurchaseRecords(orderID, buyerID int64) {
	items := s.fetchOrderItems(orderID)
	for _, it := range items {
		var wMonths int
		_ = s.DB.QueryRow(`SELECT warranty_months FROM products WHERE id = ?`, it.ProductID).Scan(&wMonths)
		if wMonths <= 0 {
			wMonths = 12
		}
		serial := fmt.Sprintf("SS-WRN-%d-%d-%d", time.Now().Year(), orderID, it.ProductID)
		validUntil := time.Now().AddDate(0, wMonths, 0)
		_, _ = s.DB.Exec(
			`INSERT OR IGNORE INTO warranties (order_id, product_id, product_title, buyer_id, serial_code, status, valid_until)
			 VALUES (?, ?, ?, ?, ?, 'faol', ?)`,
			orderID, it.ProductID, it.ProductTitle, buyerID, serial, validUntil,
		)
		_, _ = s.DB.Exec(
			`INSERT INTO product_lifecycle (product_id, product_title, buyer_id, stage, condition, note)
			 VALUES (?, ?, ?, 'foydalanilmoqda', 'Yangi', 'Buyurtma yetkazib berildi, kafolat faollashtirildi.')`,
			it.ProductID, it.ProductTitle, buyerID,
		)
	}
}

func (s *Server) handleListWarranties(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	query := `SELECT id, order_id, product_id, product_title, buyer_id, serial_code, status, claim_reason, valid_until, created_at FROM warranties`
	var args []any
	if u.Role == models.RoleBuyer {
		query += ` WHERE buyer_id = ?`
		args = append(args, u.ID)
	}
	query += ` ORDER BY id DESC`

	rows, err := s.DB.Query(query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Kafolatlarni olishda xato")
		return
	}
	defer rows.Close()

	list := []models.Warranty{}
	for rows.Next() {
		var wr models.Warranty
		if err := rows.Scan(&wr.ID, &wr.OrderID, &wr.ProductID, &wr.ProductTitle, &wr.BuyerID, &wr.SerialCode, &wr.Status, &wr.ClaimReason, &wr.ValidUntil, &wr.CreatedAt); err == nil {
			list = append(list, wr)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"warranties": list})
}

type claimWarrantyInput struct {
	Reason string `json:"reason"`
}

func (s *Server) handleClaimWarranty(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	wid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri kafolat ID")
		return
	}
	var req claimWarrantyInput
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Reason) == "" {
		writeError(w, http.StatusBadRequest, "Kafolat murojaati sababini yozing")
		return
	}

	res, err := s.DB.Exec(
		`UPDATE warranties SET status = 'murojaat_yuborilgan', claim_reason = ? WHERE id = ? AND buyer_id = ?`,
		strings.TrimSpace(req.Reason), wid, u.ID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Murojaat yuborishda xato")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeError(w, http.StatusNotFound, "Kafolat topilmadi")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "murojaat_yuborilgan"})
}

func (s *Server) handleListLifecycle(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	query := `SELECT id, product_id, product_title, buyer_id, stage, condition, note, updated_at FROM product_lifecycle`
	var args []any
	if u.Role == models.RoleBuyer {
		query += ` WHERE buyer_id = ?`
		args = append(args, u.ID)
	}
	query += ` ORDER BY id DESC`

	rows, err := s.DB.Query(query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Mahsulot taqdiri ma'lumotlarini olishda xato")
		return
	}
	defer rows.Close()

	list := []models.LifecycleRecord{}
	for rows.Next() {
		var lc models.LifecycleRecord
		if err := rows.Scan(&lc.ID, &lc.ProductID, &lc.ProductTitle, &lc.BuyerID, &lc.Stage, &lc.Condition, &lc.Note, &lc.UpdatedAt); err == nil {
			list = append(list, lc)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"lifecycle": list})
}

type lifecycleInput struct {
	ID        int64  `json:"id"`
	ProductID int64  `json:"product_id"`
	Stage     string `json:"stage"`
	Condition string `json:"condition"`
	Note      string `json:"note"`
}

func (s *Server) handleUpsertLifecycle(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var req lifecycleInput
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Stage) == "" {
		writeError(w, http.StatusBadRequest, "Bosqich ma'lumotlarini kiriting")
		return
	}

	if req.ID > 0 {
		_, err := s.DB.Exec(
			`UPDATE product_lifecycle SET stage = ?, condition = ?, note = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND buyer_id = ?`,
			req.Stage, req.Condition, req.Note, req.ID, u.ID,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Yangilashda xato")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "yangilandi"})
		return
	}

	var title string
	if err := s.DB.QueryRow(`SELECT title FROM products WHERE id = ?`, req.ProductID).Scan(&title); err != nil {
		writeError(w, http.StatusNotFound, "Mahsulot topilmadi")
		return
	}
	res, err := s.DB.Exec(
		`INSERT INTO product_lifecycle (product_id, product_title, buyer_id, stage, condition, note) VALUES (?, ?, ?, ?, ?, ?)`,
		req.ProductID, title, u.ID, req.Stage, req.Condition, req.Note,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Saqlashda xato")
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}
