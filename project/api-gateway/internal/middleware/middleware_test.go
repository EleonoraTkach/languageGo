package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"api-gateway/internal/identity"

	"github.com/golang-jwt/jwt/v5"
)

const testJWTSecret = "test-secret-key"

func TestJWTAuthMiddleware(t *testing.T) {
	createToken := func(
		t *testing.T,
		secret string,
		userID int64,
		expiresAt time.Time,
		method jwt.SigningMethod,
	) string {
		t.Helper()

		claims := JWTClaims{
			UserID: userID,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(expiresAt),
			},
		}

		token := jwt.NewWithClaims(method, claims)

		signedToken, err := token.SignedString([]byte(secret))
		if err != nil {
			t.Fatalf("failed to sign token: %v", err)
		}

		return signedToken
	}

	validToken := createToken(
		t,
		testJWTSecret,
		1,
		time.Now().Add(time.Hour),
		jwt.SigningMethodHS256,
	)

	wrongSignatureToken := createToken(
		t,
		"another-secret",
		1,
		time.Now().Add(time.Hour),
		jwt.SigningMethodHS256,
	)

	expiredToken := createToken(
		t,
		testJWTSecret,
		1,
		time.Now().Add(-time.Hour),
		jwt.SigningMethodHS256,
	)

	missingUserIDToken := createToken(
		t,
		testJWTSecret,
		0,
		time.Now().Add(time.Hour),
		jwt.SigningMethodHS256,
	)

	negativeUserIDToken := createToken(
		t,
		testJWTSecret,
		-1,
		time.Now().Add(time.Hour),
		jwt.SigningMethodHS256,
	)

	wrongAlgorithmToken := createToken(
		t,
		testJWTSecret,
		1,
		time.Now().Add(time.Hour),
		jwt.SigningMethodHS512,
	)

	tests := []struct {
		name       string
		header     string
		wantStatus int
		wantUserID int64
	}{
		{
			name:       "valid token",
			header:     "Bearer " + validToken,
			wantStatus: http.StatusOK,
			wantUserID: 1,
		},
		{
			name:       "missing authorization header",
			header:     "",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid token",
			header:     "Bearer invalid-token",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "wrong signature",
			header:     "Bearer " + wrongSignatureToken,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "expired token",
			header:     "Bearer " + expiredToken,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "missing user ID",
			header:     "Bearer " + missingUserIDToken,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "negative user ID",
			header:     "Bearer " + negativeUserIDToken,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "wrong signing algorithm",
			header:     "Bearer " + wrongAlgorithmToken,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "wrong authorization scheme",
			header:     "Basic " + validToken,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "bearer without token",
			header:     "Bearer ",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "bearer without separator",
			header:     "Bearer",
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handlerCalled := false

			nextHandler := http.HandlerFunc(func(
				w http.ResponseWriter,
				r *http.Request,
			) {
				handlerCalled = true

				userID, ok := identity.UserIDFromContext(r.Context())
				if !ok {
					t.Error("expected user ID in context")
					return
				}

				if userID != tt.wantUserID {
					t.Errorf(
						"user ID = %d, want %d",
						userID,
						tt.wantUserID,
					)
				}

				w.WriteHeader(http.StatusOK)
			})

			handler := JWTAuth(testJWTSecret)(nextHandler)

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf(
					"status = %d, want %d",
					rec.Code,
					tt.wantStatus,
				)
			}

			if tt.wantStatus == http.StatusOK && !handlerCalled {
				t.Error("next handler was not called for valid token")
			}

			if tt.wantStatus != http.StatusOK && handlerCalled {
				t.Error("next handler was called for invalid token")
			}
		})
	}
}
