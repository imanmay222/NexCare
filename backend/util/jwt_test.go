package util

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestGetSecretKeyPriorityAndFallback(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", "")
	t.Setenv("JWT_SECRET", "")
	if got := string(GetSecretKey()); got != "nexcare__secret__key" {
		t.Fatalf("expected default fallback key, got %q", got)
	}

	t.Setenv("JWT_SECRET", "secondary-secret")
	if got := string(GetSecretKey()); got != "secondary-secret" {
		t.Fatalf("expected JWT_SECRET, got %q", got)
	}

	t.Setenv("JWT_SECRET_KEY", "primary-secret")
	if got := string(GetSecretKey()); got != "primary-secret" {
		t.Fatalf("expected JWT_SECRET_KEY, got %q", got)
	}
}

func TestGenerateJWTAndRefreshToken(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", "unit-test-secret")

	accessToken, err := GenerateJWT("user-123", "test@example.com")
	if err != nil {
		t.Fatalf("GenerateJWT() error = %v", err)
	}
	parsedAccess, err := jwt.Parse(accessToken, func(token *jwt.Token) (interface{}, error) {
		return GetSecretKey(), nil
	})
	if err != nil || !parsedAccess.Valid {
		t.Fatalf("expected valid access token, err=%v", err)
	}

	refreshToken, err := GenerateRefreshToken("user-123", "test@example.com")
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}
	parsedRefresh, err := jwt.Parse(refreshToken, func(token *jwt.Token) (interface{}, error) {
		return GetSecretKey(), nil
	})
	if err != nil || !parsedRefresh.Valid {
		t.Fatalf("expected valid refresh token, err=%v", err)
	}
	claims := parsedRefresh.Claims.(jwt.MapClaims)
	if _, ok := claims["iat"].(float64); !ok {
		t.Fatalf("expected numeric iat claim, got %T", claims["iat"])
	}
}

func TestSetAuthCookieModes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("local http mode", func(t *testing.T) {
		t.Setenv("COOKIE_SECURE", "false")
		t.Setenv("COOKIE_DOMAIN", "")
		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)

		SetAuthCookie(ctx, "token", "abc", 900)
		cookies := w.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("expected 1 cookie, got %d", len(cookies))
		}
		if cookies[0].Secure || cookies[0].SameSite != http.SameSiteLaxMode {
			t.Fatalf("unexpected local cookie flags: secure=%v samesite=%v", cookies[0].Secure, cookies[0].SameSite)
		}
	})

	t.Run("production https mode", func(t *testing.T) {
		t.Setenv("COOKIE_SECURE", "true")
		t.Setenv("COOKIE_DOMAIN", "")
		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)

		SetAuthCookie(ctx, "token", "abc", 900)
		cookies := w.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("expected 1 cookie, got %d", len(cookies))
		}
		if !cookies[0].Secure || cookies[0].SameSite != http.SameSiteNoneMode {
			t.Fatalf("unexpected prod cookie flags: secure=%v samesite=%v", cookies[0].Secure, cookies[0].SameSite)
		}
	})
}
