package api

import (
	"database/sql"
	"net/http"
	"strings"

	"smart-savdo/backend/internal/auth"
	"smart-savdo/backend/internal/models"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Role     string `json:"role"`
	City     string `json:"city"`
}

type switchRoleRequest struct {
	Role string `json:"role"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "So'rov ma'lumotlari noto'g'ri")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	var u models.User
	var passHash string
	err := s.DB.QueryRow(
		`SELECT id, name, email, phone, password_hash, role, status, city, created_at FROM users WHERE lower(email) = ?`,
		email,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &passHash, &u.Role, &u.Status, &u.City, &u.CreatedAt)
	if err == sql.ErrNoRows || !auth.VerifyPassword(req.Password, passHash) {
		writeError(w, http.StatusUnauthorized, "Email yoki parol noto'g'ri")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Server xatosi")
		return
	}
	if u.Status == "bloklangan" {
		writeError(w, http.StatusForbidden, "Hisobingiz bloklangan")
		return
	}
	token, err := auth.GenerateToken(u)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Token yaratib bo'lmadi")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": u})
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "So'rov ma'lumotlari noto'g'ri")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)
	req.City = strings.TrimSpace(req.City)
	if req.City == "" {
		req.City = "Toshkent"
	}
	if req.Role == "" {
		req.Role = models.RoleBuyer
	}
	if req.Name == "" || req.Email == "" || len(req.Password) < 4 {
		writeError(w, http.StatusBadRequest, "Ism, email va kamida 4 belgili parol kiriting")
		return
	}
	// Public registration only allows buyer, seller, or courier to keep admin/inspector/support protected.
	if req.Role != models.RoleBuyer && req.Role != models.RoleSeller && req.Role != models.RoleCourier {
		writeError(w, http.StatusBadRequest, "Ro'yxatdan o'tishda faqat xaridor, sotuvchi yoki yetkazib_beruvchi rolini tanlash mumkin")
		return
	}

	res, err := s.DB.Exec(
		`INSERT INTO users (name, email, phone, password_hash, role, status, city) VALUES (?, ?, ?, ?, ?, 'faol', ?)`,
		req.Name, req.Email, req.Phone, auth.HashPassword(req.Password), req.Role, req.City,
	)
	if err != nil {
		writeError(w, http.StatusConflict, "Bu email bilan foydalanuvchi allaqachon mavjud")
		return
	}
	uid, _ := res.LastInsertId()

	// If seller registers, automatically provision a default local store.
	if req.Role == models.RoleSeller {
		_, _ = s.DB.Exec(
			`INSERT INTO stores (seller_id, name, category, address, city, distance_km, working_hours, phone, rating, is_verified)
			 VALUES (?, ?, 'Umumiy', 'Markaziy ko''cha, 1', ?, 1.5, '09:00 - 20:00', ?, 4.8, 1)`,
			uid, req.Name+" Do'koni", req.City, req.Phone,
		)
	}

	var u models.User
	_ = s.DB.QueryRow(
		`SELECT id, name, email, phone, role, status, city, created_at FROM users WHERE id = ?`,
		uid,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &u.Role, &u.Status, &u.City, &u.CreatedAt)

	token, _ := auth.GenerateToken(u)
	writeJSON(w, http.StatusCreated, map[string]any{"token": token, "user": u})
}

// handleSwitchRole signs into the seeded demo account for the requested role so all 6 roles can be tested easily.
func (s *Server) handleSwitchRole(w http.ResponseWriter, r *http.Request) {
	var req switchRoleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Rol tanlanmadi")
		return
	}
	if !models.ValidRoles[req.Role] {
		writeError(w, http.StatusBadRequest, "Noto'g'ri rol")
		return
	}
	var u models.User
	err := s.DB.QueryRow(
		`SELECT id, name, email, phone, role, status, city, created_at FROM users WHERE role = ? AND status = 'faol' ORDER BY id ASC LIMIT 1`,
		req.Role,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &u.Role, &u.Status, &u.City, &u.CreatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "Ushbu rol uchun faol foydalanuvchi topilmadi")
		return
	}
	token, err := auth.GenerateToken(u)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Token xatosi")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": u})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"user": u})
}
