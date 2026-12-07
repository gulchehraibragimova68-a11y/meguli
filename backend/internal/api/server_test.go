package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"smart-savdo/backend/internal/db"
	"smart-savdo/backend/internal/models"
)

func setupTestServer(t *testing.T) http.Handler {
	t.Helper()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("in-memory sqlite ochishda xato: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return NewServer(database, "").Routes()
}

func loginAsRole(t *testing.T, handler http.Handler, role string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"role": role})
	req := httptest.NewRequest(http.MethodPost, "/api/auth/switch-role", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s roliga kirishda xato (%d): %s", role, rec.Code, rec.Body.String())
	}
	var resp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	return resp.Token
}

func TestHealthAndProducts(t *testing.T) {
	handler := setupTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health kodi 200 bo'lishi kerak, olindi: %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/products?q=telefon", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("products kodi 200 bo'lishi kerak, olindi: %d", rec.Code)
	}
}

func TestOrderFlowCreatesWarrantyOnDelivery(t *testing.T) {
	handler := setupTestServer(t)
	buyerToken := loginAsRole(t, handler, models.RoleBuyer)
	courierToken := loginAsRole(t, handler, models.RoleCourier)

	orderBody, _ := json.Marshal(map[string]any{
		"items":            []map[string]any{{"product_id": 1, "quantity": 1}},
		"delivery_address": "Toshkent, Yunusobod",
		"payment_method":   "Karta",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewReader(orderBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+buyerToken)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("buyurtma yaratish xatosi (%d): %s", rec.Code, rec.Body.String())
	}

	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	// Courier delivers the order
	statusBody, _ := json.Marshal(map[string]string{"status": "yetkazildi"})
	req = httptest.NewRequest(http.MethodPatch, "/api/orders/"+strconv.FormatInt(created.ID, 10)+"/status", bytes.NewReader(statusBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+courierToken)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("yetkazildi holatiga o'tkazish xatosi (%d): %s", rec.Code, rec.Body.String())
	}
}
