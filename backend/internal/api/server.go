package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"smart-savdo/backend/internal/auth"
	"smart-savdo/backend/internal/models"
)

type Server struct {
	DB        *sql.DB
	StaticDir string
}

func NewServer(db *sql.DB, staticDir string) *Server {
	return &Server{DB: db, StaticDir: staticDir}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	// Health
	mux.HandleFunc("GET /api/health", s.handleHealth)

	// Auth
	mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/auth/register", s.handleRegister)
	mux.HandleFunc("POST /api/auth/switch-role", s.handleSwitchRole)
	mux.HandleFunc("GET /api/auth/me", s.requireAuth(s.handleMe))

	// Catalog & Stores
	mux.HandleFunc("GET /api/categories", s.handleCategories)
	mux.HandleFunc("GET /api/products", s.handleListProducts)
	mux.HandleFunc("GET /api/products/{id}", s.handleGetProduct)
	mux.HandleFunc("POST /api/products", s.requireRole(s.handleCreateProduct, models.RoleSeller, models.RoleAdmin))
	mux.HandleFunc("PUT /api/products/{id}", s.requireRole(s.handleUpdateProduct, models.RoleSeller, models.RoleAdmin))
	mux.HandleFunc("DELETE /api/products/{id}", s.requireRole(s.handleDeleteProduct, models.RoleSeller, models.RoleAdmin))
	mux.HandleFunc("POST /api/products/{id}/reviews", s.requireRole(s.handleCreateReview, models.RoleBuyer))

	mux.HandleFunc("GET /api/stores", s.handleListStores)
	mux.HandleFunc("GET /api/stores/{id}/messages", s.requireAuth(s.handleGetStoreMessages))
	mux.HandleFunc("POST /api/stores/{id}/contact", s.requireAuth(s.handleContactStore))

	// Orders, Warranties & Lifecycle
	mux.HandleFunc("GET /api/orders", s.requireAuth(s.handleListOrders))
	mux.HandleFunc("POST /api/orders", s.requireRole(s.handleCreateOrder, models.RoleBuyer))
	mux.HandleFunc("PATCH /api/orders/{id}/status", s.requireAuth(s.handleUpdateOrderStatus))

	mux.HandleFunc("GET /api/warranties", s.requireAuth(s.handleListWarranties))
	mux.HandleFunc("POST /api/warranties/{id}/claim", s.requireRole(s.handleClaimWarranty, models.RoleBuyer))

	mux.HandleFunc("GET /api/lifecycle", s.requireAuth(s.handleListLifecycle))
	mux.HandleFunc("POST /api/lifecycle", s.requireRole(s.handleUpsertLifecycle, models.RoleBuyer))

	// Smart Features & Analytics
	mux.HandleFunc("GET /api/analytics", s.requireAuth(s.handleAnalytics))
	mux.HandleFunc("POST /api/assistant/chat", s.handleAssistantChat)
	mux.HandleFunc("GET /api/support/tickets", s.requireAuth(s.handleListSupportTickets))
	mux.HandleFunc("POST /api/support/solve", s.requireAuth(s.handleSmartSolve))
	mux.HandleFunc("PATCH /api/support/tickets/{id}", s.requireRole(s.handleReplySupportTicket, models.RoleSupport, models.RoleAdmin))

	// Inspector
	mux.HandleFunc("GET /api/inspector/dashboard", s.requireRole(s.handleInspectorDashboard, models.RoleInspector, models.RoleAdmin))
	mux.HandleFunc("POST /api/inspector/products/{id}/verify", s.requireRole(s.handleVerifyProduct, models.RoleInspector, models.RoleAdmin))
	mux.HandleFunc("POST /api/complaints", s.requireRole(s.handleCreateComplaint, models.RoleBuyer))
	mux.HandleFunc("PATCH /api/complaints/{id}", s.requireRole(s.handleResolveComplaint, models.RoleInspector, models.RoleAdmin))

	// Admin
	mux.HandleFunc("GET /api/admin/dashboard", s.requireRole(s.handleAdminDashboard, models.RoleAdmin))
	mux.HandleFunc("PATCH /api/admin/users/{id}/status", s.requireRole(s.handleAdminUserStatus, models.RoleAdmin))
	mux.HandleFunc("POST /api/admin/fraud-alerts/{id}/resolve", s.requireRole(s.handleResolveFraudAlert, models.RoleAdmin, models.RoleInspector))

	// Static SPA fallback if frontend/dist exists
	if s.StaticDir != "" {
		mux.Handle("/", s.spaHandler())
	}

	return withCORS(mux)
}

func (s *Server) spaHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "API endpoint topilmadi")
			return
		}
		clean := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		target := filepath.Join(s.StaticDir, clean)
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			http.ServeFile(w, r, target)
			return
		}
		indexFile := filepath.Join(s.StaticDir, "index.html")
		if _, err := os.Stat(indexFile); err == nil {
			http.ServeFile(w, r, indexFile)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{
			"name":    "Smart Savdo API",
			"status":  "ishlamoqda",
			"message": "Frontend hali build qilinmagan. /api/health manzilini tekshiring.",
		})
	})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authenticateRequest(r *http.Request) (models.User, error) {
	tok := auth.ExtractBearerToken(r)
	if tok == "" {
		return models.User{}, sql.ErrNoRows
	}
	payload, err := auth.ParseToken(tok)
	if err != nil {
		return models.User{}, err
	}
	var u models.User
	err = s.DB.QueryRow(
		`SELECT id, name, email, phone, role, status, city, created_at FROM users WHERE id = ?`,
		payload.UserID,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &u.Role, &u.Status, &u.City, &u.CreatedAt)
	return u, err
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.authenticateRequest(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "Tizimga kirish talab etiladi")
			return
		}
		if u.Status == "bloklangan" {
			writeError(w, http.StatusForbidden, "Hisobingiz xavfsizlik sababli bloklangan")
			return
		}
		next(w, r.WithContext(auth.WithUser(r.Context(), u)))
	}
}

func (s *Server) requireRole(next http.HandlerFunc, roles ...string) http.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, role := range roles {
		allowed[role] = true
	}
	return s.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		u, ok := auth.UserFromContext(r.Context())
		if !ok || !allowed[u.Role] {
			writeError(w, http.StatusForbidden, "Ushbu amal uchun ruxsatingiz yetarli emas")
			return
		}
		next(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"app":    "Smart Savdo",
	})
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
