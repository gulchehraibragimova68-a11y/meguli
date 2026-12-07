package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"smart-savdo/backend/internal/auth"
	"smart-savdo/backend/internal/models"
	"smart-savdo/backend/internal/smart"
)

func (s *Server) handleAnalytics(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	resp := models.AnalyticsResponse{
		Role:              u.Role,
		CategoryBreakdown: []models.CategoryStat{},
	}

	if u.Role == models.RoleSeller {
		_ = s.DB.QueryRow(
			`SELECT COALESCE(SUM(total_amount), 0), COUNT(*) FROM orders WHERE seller_id = ? AND status != 'bekor_qilindi'`,
			u.ID,
		).Scan(&resp.TotalRevenue, &resp.TotalOrders)
		_ = s.DB.QueryRow(
			`SELECT COUNT(*) FROM orders WHERE seller_id = ? AND status = 'yetkazildi'`,
			u.ID,
		).Scan(&resp.DeliveredOrders)
		if resp.TotalOrders > 0 {
			resp.AverageOrder = resp.TotalRevenue / int64(resp.TotalOrders)
		}

		rows, err := s.DB.Query(`
			SELECT p.category, COALESCE(SUM(oi.unit_price * oi.quantity), 0), COALESCE(SUM(oi.quantity), 0)
			FROM order_items oi
			JOIN orders o ON o.id = oi.order_id
			JOIN products p ON p.id = oi.product_id
			WHERE o.seller_id = ? AND o.status != 'bekor_qilindi'
			GROUP BY p.category ORDER BY 2 DESC`, u.ID)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var cs models.CategoryStat
				if err := rows.Scan(&cs.Category, &cs.Amount, &cs.Count); err == nil {
					resp.CategoryBreakdown = append(resp.CategoryBreakdown, cs)
				}
			}
		}
		resp.Insight = fmt.Sprintf("Jami %d ta faol buyurtma va %d ta muvaffaqiyatli yetkazib berish qayd etildi.", resp.TotalOrders, resp.DeliveredOrders)
		writeJSON(w, http.StatusOK, resp)
		return
	}

	// Buyer or general analytics
	_ = s.DB.QueryRow(
		`SELECT COALESCE(SUM(total_amount), 0), COUNT(*) FROM orders WHERE buyer_id = ? AND status != 'bekor_qilindi'`,
		u.ID,
	).Scan(&resp.TotalSpent, &resp.TotalOrders)
	_ = s.DB.QueryRow(
		`SELECT COUNT(*) FROM warranties WHERE buyer_id = ? AND status = 'faol'`,
		u.ID,
	).Scan(&resp.ActiveWarranties)
	if resp.TotalOrders > 0 {
		resp.AverageOrder = resp.TotalSpent / int64(resp.TotalOrders)
	}

	rows, err := s.DB.Query(`
		SELECT p.category, COALESCE(SUM(oi.unit_price * oi.quantity), 0), COALESCE(SUM(oi.quantity), 0)
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		JOIN products p ON p.id = oi.product_id
		WHERE o.buyer_id = ? AND o.status != 'bekor_qilindi'
		GROUP BY p.category ORDER BY 2 DESC`, u.ID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var cs models.CategoryStat
			if err := rows.Scan(&cs.Category, &cs.Amount, &cs.Count); err == nil {
				resp.CategoryBreakdown = append(resp.CategoryBreakdown, cs)
			}
		}
	}

	if len(resp.CategoryBreakdown) > 0 {
		resp.Insight = fmt.Sprintf("Eng ko'p xarid '%s' kategoriyasida (%d ta faol kafolat mavjud).", resp.CategoryBreakdown[0].Category, resp.ActiveWarranties)
	} else {
		resp.Insight = "Hali xaridlar yo'q. Birinchi buyurtmangizdan so'ng xaridlar tahlili shakllanadi."
	}
	writeJSON(w, http.StatusOK, resp)
}

type assistantRequest struct {
	Message string `json:"message"`
}

func (s *Server) handleAssistantChat(w http.ResponseWriter, r *http.Request) {
	var req assistantRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "So'rov noto'g'ri")
		return
	}
	catalog, err := s.fetchAllProducts(false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Katalog bilan bog'lanishda xato")
		return
	}
	result := smart.AssistantRespond(req.Message, catalog)
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleListSupportTickets(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	query := `
		SELECT t.id, t.user_id, COALESCE(u.name, ''), t.category, t.issue, t.auto_solution, t.assigned_role, t.status, t.support_reply, t.created_at
		FROM support_tickets t
		LEFT JOIN users u ON u.id = t.user_id`
	var args []any
	if u.Role != models.RoleSupport && u.Role != models.RoleAdmin && u.Role != models.RoleInspector {
		query += ` WHERE t.user_id = ?`
		args = append(args, u.ID)
	}
	query += ` ORDER BY t.id DESC`

	rows, err := s.DB.Query(query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Murojaatlarni olishda xato")
		return
	}
	defer rows.Close()

	tickets := []models.SupportTicket{}
	for rows.Next() {
		var t models.SupportTicket
		if err := rows.Scan(&t.ID, &t.UserID, &t.UserName, &t.Category, &t.Issue, &t.AutoSolution, &t.AssignedRole, &t.Status, &t.SupportReply, &t.CreatedAt); err == nil {
			tickets = append(tickets, t)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"tickets": tickets})
}

type solveIssueInput struct {
	Issue string `json:"issue"`
}

func (s *Server) handleSmartSolve(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var req solveIssueInput
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Issue) == "" {
		writeError(w, http.StatusBadRequest, "Muammo tavsifini kiriting")
		return
	}

	diag := smart.DiagnoseIssue(req.Issue)
	status := "avtomatik_yechim"
	if diag.NeedsHuman {
		status = "operatorga_yuborildi"
	}

	res, err := s.DB.Exec(
		`INSERT INTO support_tickets (user_id, category, issue, auto_solution, assigned_role, status) VALUES (?, ?, ?, ?, ?, ?)`,
		u.ID, diag.Category, strings.TrimSpace(req.Issue), diag.AutoSolution, diag.AssignedRole, status,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Murojaatni saqlashda xato")
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, map[string]any{
		"id":            id,
		"category":      diag.Category,
		"auto_solution": diag.AutoSolution,
		"assigned_role": diag.AssignedRole,
		"status":        status,
	})
}

type supportReplyInput struct {
	Reply  string `json:"support_reply"`
	Status string `json:"status"`
}

func (s *Server) handleReplySupportTicket(w http.ResponseWriter, r *http.Request) {
	tid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri ID")
		return
	}
	var req supportReplyInput
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Reply) == "" {
		writeError(w, http.StatusBadRequest, "Javob matnini kiriting")
		return
	}
	st := req.Status
	if st == "" {
		st = "yopildi"
	}
	_, err = s.DB.Exec(`UPDATE support_tickets SET support_reply = ?, status = ? WHERE id = ?`, strings.TrimSpace(req.Reply), st, tid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Yangilashda xato")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": st})
}

func (s *Server) handleInspectorDashboard(w http.ResponseWriter, r *http.Request) {
	products, err := s.fetchAllProducts(true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Mahsulotlarni olishda xato")
		return
	}

	rows, err := s.DB.Query(`
		SELECT c.id, c.order_id, c.product_id, c.reporter_id, COALESCE(u.name, ''), c.subject, c.description, c.status, c.resolution, c.created_at
		FROM complaints c
		LEFT JOIN users u ON u.id = c.reporter_id
		ORDER BY c.id DESC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Shikoyatlarni olishda xato")
		return
	}
	defer rows.Close()

	complaints := []models.Complaint{}
	for rows.Next() {
		var c models.Complaint
		var oid, pid *int64
		if err := rows.Scan(&c.ID, &oid, &pid, &c.ReporterID, &c.Reporter, &c.Subject, &c.Description, &c.Status, &c.Resolution, &c.CreatedAt); err == nil {
			c.OrderID = oid
			c.ProductID = pid
			complaints = append(complaints, c)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"products":   products,
		"complaints": complaints,
	})
}

type verifyProductInput struct {
	QualityStatus string `json:"quality_status"`
	QualityScore  int    `json:"quality_score"`
	InspectorNote string `json:"inspector_note"`
}

func (s *Server) handleVerifyProduct(w http.ResponseWriter, r *http.Request) {
	pid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri ID")
		return
	}
	var req verifyProductInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri ma'lumot")
		return
	}
	if req.QualityStatus != "tasdiqlangan" && req.QualityStatus != "tekshiruvda" && req.QualityStatus != "rad_etilgan" {
		writeError(w, http.StatusBadRequest, "Holat 'tasdiqlangan', 'tekshiruvda' yoki 'rad_etilgan' bo'lishi kerak")
		return
	}
	if req.QualityScore < 0 || req.QualityScore > 100 {
		req.QualityScore = 85
	}

	_, err = s.DB.Exec(
		`UPDATE products SET quality_status = ?, quality_score = ?, inspector_note = ? WHERE id = ?`,
		req.QualityStatus, req.QualityScore, strings.TrimSpace(req.InspectorNote), pid,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Sifat holatini yangilashda xato")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"quality_status": req.QualityStatus})
}

type complaintInput struct {
	OrderID     *int64 `json:"order_id"`
	ProductID   *int64 `json:"product_id"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
}

func (s *Server) handleCreateComplaint(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var req complaintInput
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Subject) == "" {
		writeError(w, http.StatusBadRequest, "Shikoyat mavzusi va tavsifini kiriting")
		return
	}
	res, err := s.DB.Exec(
		`INSERT INTO complaints (order_id, product_id, reporter_id, subject, description, status) VALUES (?, ?, ?, ?, ?, 'ochiq')`,
		req.OrderID, req.ProductID, u.ID, strings.TrimSpace(req.Subject), strings.TrimSpace(req.Description),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Shikoyat yuborishda xato")
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

type resolveComplaintInput struct {
	Status     string `json:"status"`
	Resolution string `json:"resolution"`
}

func (s *Server) handleResolveComplaint(w http.ResponseWriter, r *http.Request) {
	cid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri ID")
		return
	}
	var req resolveComplaintInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri ma'lumot")
		return
	}
	st := req.Status
	if st == "" {
		st = "hal_qilindi"
	}
	_, err = s.DB.Exec(`UPDATE complaints SET status = ?, resolution = ? WHERE id = ?`, st, strings.TrimSpace(req.Resolution), cid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Shikoyatni yangilashda xato")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": st})
}

func (s *Server) handleAdminDashboard(w http.ResponseWriter, r *http.Request) {
	uRows, err := s.DB.Query(`SELECT id, name, email, phone, role, status, city, created_at FROM users ORDER BY id ASC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Foydalanuvchilarni olishda xato")
		return
	}
	defer uRows.Close()

	users := []models.User{}
	for uRows.Next() {
		var usr models.User
		if err := uRows.Scan(&usr.ID, &usr.Name, &usr.Email, &usr.Phone, &usr.Role, &usr.Status, &usr.City, &usr.CreatedAt); err == nil {
			users = append(users, usr)
		}
	}

	fRows, err := s.DB.Query(`SELECT id, target_type, target_id, severity, reason, status, created_at FROM fraud_alerts ORDER BY id DESC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Xavfsizlik ogohlantirishlarini olishda xato")
		return
	}
	defer fRows.Close()

	alerts := []models.FraudAlert{}
	for fRows.Next() {
		var fa models.FraudAlert
		if err := fRows.Scan(&fa.ID, &fa.TargetType, &fa.TargetID, &fa.Severity, &fa.Reason, &fa.Status, &fa.CreatedAt); err == nil {
			alerts = append(alerts, fa)
		}
	}

	var totalOrders int
	var totalVolume int64
	_ = s.DB.QueryRow(`SELECT COUNT(*), COALESCE(SUM(total_amount), 0) FROM orders`).Scan(&totalOrders, &totalVolume)

	writeJSON(w, http.StatusOK, map[string]any{
		"users":        users,
		"fraud_alerts": alerts,
		"stats": map[string]any{
			"total_users":  len(users),
			"total_orders": totalOrders,
			"total_volume": totalVolume,
		},
	})
}

type userStatusInput struct {
	Status string `json:"status"`
}

func (s *Server) handleAdminUserStatus(w http.ResponseWriter, r *http.Request) {
	uid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri ID")
		return
	}
	var req userStatusInput
	if err := decodeJSON(r, &req); err != nil || (req.Status != "faol" && req.Status != "bloklangan") {
		writeError(w, http.StatusBadRequest, "Holat 'faol' yoki 'bloklangan' bo'lishi kerak")
		return
	}
	_, err = s.DB.Exec(`UPDATE users SET status = ? WHERE id = ?`, req.Status, uid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Foydalanuvchi holatini yangilashda xato")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": req.Status})
}

type resolveFraudInput struct {
	Status string `json:"status"`
}

func (s *Server) handleResolveFraudAlert(w http.ResponseWriter, r *http.Request) {
	aid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri ID")
		return
	}
	var req resolveFraudInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri ma'lumot")
		return
	}
	st := req.Status
	if st == "" {
		st = "tasdiqlandi"
	}
	_, err = s.DB.Exec(`UPDATE fraud_alerts SET status = ? WHERE id = ?`, st, aid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ogohlantirishni yangilashda xato")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": st})
}
