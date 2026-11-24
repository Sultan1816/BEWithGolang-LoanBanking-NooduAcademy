package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"noodu-login-service/internal/audit"
	"noodu-login-service/internal/auth"
	"noodu-login-service/internal/users"
)

type auditStore interface {
	Record(ctx context.Context, userID *int64, endpoint, httpMethod string, statusCode *int) (audit.AuditLog, error)
	ListByUserID(ctx context.Context, userID int64, limit int) ([]audit.AuditLog, error)
	ListAll(ctx context.Context, limit int) ([]audit.AuditLog, error)
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

// SetAuditStore mendaftarkan audit store ke dalam Server.
func (server *Server) SetAuditStore(store auditStore) {
	server.auditLogs = store
}

// auditMiddleware secara otomatis mencatat setiap aktivitas/request HTTP ke dalam tabel api_audit_logs.
func (server *Server) auditMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		// Abaikan health check dan CORS preflight
		if request.URL.Path == "/healthz" || request.URL.Path == "/readyz" || request.Method == http.MethodOptions {
			next.ServeHTTP(w, request)
			return
		}

		// Abaikan pemanggilan GET audit-logs agar tidak menghasilkan log berantai (recursive)
		if strings.HasPrefix(request.URL.Path, "/api/v1/audit-log") && request.Method == http.MethodGet {
			next.ServeHTTP(w, request)
			return
		}

		recorder := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(recorder, request)

		if server.auditLogs != nil {
			userID := server.extractUserID(request)
			statusCode := recorder.statusCode
			endpoint := request.URL.Path
			method := request.Method

			// Rekam audit log secara asynchronous agar tidak menambah latency respon
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_, _ = server.auditLogs.Record(ctx, userID, endpoint, method, &statusCode)
			}()
		}
	})
}

func (server *Server) extractUserID(request *http.Request) *int64 {
	if val := request.Context().Value(claimsContextKey{}); val != nil {
		if claims, ok := val.(*auth.Claims); ok {
			if id, err := strconv.ParseInt(claims.Subject, 10, 64); err == nil && id > 0 {
				return &id
			}
		}
	}
	parts := strings.Fields(request.Header.Get("Authorization"))
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") && server.tokens != nil {
		if claims, err := server.tokens.Verify(parts[1]); err == nil {
			if id, err := strconv.ParseInt(claims.Subject, 10, 64); err == nil && id > 0 {
				return &id
			}
		}
	}
	return nil
}

// recordAuditLog menangani permintaan eksplisit untuk mencatat audit log (POST /api/v1/audit-logs).
func (server *Server) recordAuditLog(w http.ResponseWriter, request *http.Request) {
	if server.auditLogs == nil {
		writeError(w, http.StatusServiceUnavailable, "service_unavailable", "Layanan audit log belum aktif")
		return
	}

	var input struct {
		UserID     *int64  `json:"user_id"`
		Endpoint   string  `json:"endpoint"`
		HTTPMethod string  `json:"http_method"`
		StatusCode *int    `json:"status_code"`
	}
	if err := decodeJSON(w, request, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "Body harus berupa JSON audit log yang valid")
		return
	}

	endpoint := strings.TrimSpace(input.Endpoint)
	method := strings.ToUpper(strings.TrimSpace(input.HTTPMethod))
	if endpoint == "" || method == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "endpoint dan http_method wajib diisi")
		return
	}

	// Gunakan user_id dari token jika user terautentikasi
	userID := server.extractUserID(request)
	if userID == nil && input.UserID != nil {
		userID = input.UserID
	}

	statusCode := http.StatusOK
	if input.StatusCode != nil {
		statusCode = *input.StatusCode
	}

	logEntry, err := server.auditLogs.Record(request.Context(), userID, endpoint, method, &statusCode)
	if err != nil {
		log.Printf("record manual audit log: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Gagal menyimpan catatan audit log")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"data": logEntry})
}

// getAuditLogs menangani permintaan untuk mengawasi/melihat daftar audit logs (GET /api/v1/audit-logs).
func (server *Server) getAuditLogs(w http.ResponseWriter, request *http.Request) {
	if server.auditLogs == nil {
		writeError(w, http.StatusServiceUnavailable, "service_unavailable", "Layanan audit log belum aktif")
		return
	}

	userID := authenticatedUserID(request)
	user, err := server.store.ByID(request.Context(), userID)
	if errors.Is(err, users.ErrNotFound) || (err == nil && !user.IsActive) {
		writeError(w, http.StatusUnauthorized, "invalid_token", "Token tidak berlaku")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "Permintaan tidak dapat diproses")
		return
	}

	limit := 50
	if l := request.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	var logs []audit.AuditLog
	// Jika query param all=true disertakan, tampilkan semua log. Jika tidak, tampilkan milik user yang login.
	if strings.EqualFold(request.URL.Query().Get("all"), "true") {
		logs, err = server.auditLogs.ListAll(request.Context(), limit)
	} else {
		logs, err = server.auditLogs.ListByUserID(request.Context(), userID, limit)
	}

	if err != nil {
		log.Printf("get audit logs for user %d: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Gagal membaca catatan audit log")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": logs})
}
