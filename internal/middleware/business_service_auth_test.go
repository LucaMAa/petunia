package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestBusinessServiceAuthRequiresServiceJWT(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := strings.Repeat("s", 40)
	t.Setenv("JWT_SECRET", secret)
	router := gin.New()
	router.POST("/internal", BusinessServiceAuth(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	unauthorized := httptest.NewRecorder()
	router.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodPost, "/internal", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("missing token returned status %d", unauthorized.Code)
	}

	claims := jwt.MapClaims{
		"iss": "petunia-business-service", "role": "BUSINESS_SERVICE",
		"iat": time.Now().Unix(), "exp": time.Now().Add(time.Minute).Unix(),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/internal", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	accepted := httptest.NewRecorder()
	router.ServeHTTP(accepted, request)
	if accepted.Code != http.StatusNoContent {
		t.Fatalf("valid service token returned status %d", accepted.Code)
	}
}
