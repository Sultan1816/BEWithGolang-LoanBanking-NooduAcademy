package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"noodu-login-service/internal/audit"
	"noodu-login-service/internal/auth"
	"noodu-login-service/internal/users"
)

type testAuditStore struct {
	mu      sync.Mutex
	records []audit.AuditLog
}

func (s *testAuditStore) Record(_ context.Context, userID *int64, endpoint, httpMethod string, statusCode *int) (audit.AuditLog, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := audit.AuditLog{
		ID:         int64(len(s.records) + 1),
		UserID:     userID,
		Endpoint:   endpoint,
		HTTPMethod: httpMethod,
		StatusCode: statusCode,
	}
	s.records = append(s.records, entry)
	return entry, nil
}

func (s *testAuditStore) ListByUserID(_ context.Context, userID int64, _ int) ([]audit.AuditLog, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var result []audit.AuditLog
	for _, r := range s.records {
		if r.UserID != nil && *r.UserID == userID {
			result = append(result, r)
		}
	}
	return result, nil
}

func (s *testAuditStore) ListAll(_ context.Context, _ int) ([]audit.AuditLog, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.records, nil
}

func TestRecordAndGetAuditLogs(t *testing.T) {
	userStore := &testStore{user: users.User{ID: 7, Username: "alice", Email: "alice@example.com", IsActive: true}}
	tokens := auth.NewTokenManager([]byte("0123456789abcdef0123456789abcdef"), "issuer", "audience", time.Minute)
	auditStore := &testAuditStore{}
	server := New(userStore, testPinger{}, tokens, "")
	server.SetAuditStore(auditStore)

	token, _, err := tokens.Issue(userStore.user.ID)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Test POST /api/v1/audit-logs
	bodyJSON := `{"endpoint":"/api/v1/loans/disburse","http_method":"POST","status_code":200}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/audit-logs", strings.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp := httptest.NewRecorder()
	server.Handler().ServeHTTP(resp, req)

	if resp.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", resp.Code, http.StatusCreated, resp.Body.String())
	}

	var createdResp struct {
		Data audit.AuditLog `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&createdResp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if createdResp.Data.Endpoint != "/api/v1/loans/disburse" {
		t.Fatalf("endpoint = %s, want /api/v1/loans/disburse", createdResp.Data.Endpoint)
	}
	if createdResp.Data.HTTPMethod != "POST" {
		t.Fatalf("http_method = %s, want POST", createdResp.Data.HTTPMethod)
	}
	if createdResp.Data.UserID == nil || *createdResp.Data.UserID != 7 {
		t.Fatalf("user_id = %v, want 7", createdResp.Data.UserID)
	}

	// 2. Test GET /api/v1/audit-logs
	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/audit-logs", nil)
	getReq.Header.Set("Authorization", "Bearer "+token)
	getResp := httptest.NewRecorder()
	server.Handler().ServeHTTP(getResp, getReq)

	if getResp.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d; body: %s", getResp.Code, http.StatusOK, getResp.Body.String())
	}
}
