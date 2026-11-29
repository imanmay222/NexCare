package controllers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestUserAuthValidationAndUnauthenticatedResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/users/me", Me)
	router.POST("/users/otp", Generate_StoreOTP)
	router.POST("/users/", PostUser)
	router.POST("/users/logout", LogoutUser)
	router.GET("/patient/getAllAppointmentDetails", GetAllAppointmentDetails)

	t.Run("GET /users/me without refresh_token returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d (%s)", w.Code, w.Body.String())
		}
	})

	t.Run("POST /users/otp with missing email returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/users/otp", strings.NewReader(`{"isLogin":true}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
		}
	})

	t.Run("POST /users/ with missing otp returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/users/", strings.NewReader(`{"email":"a@b.com","isLogin":true}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
		}
	})

	t.Run("POST /users/logout without refresh_token returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/users/logout", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d (%s)", w.Code, w.Body.String())
		}
	})

	t.Run("GET /patient/getAllAppointmentDetails with bad date returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/patient/getAllAppointmentDetails?date=bad-date", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
		}
	})
}
