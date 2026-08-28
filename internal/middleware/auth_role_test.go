package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"petunia/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func roleToken(t *testing.T, secret, role string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, config.Claims{
		UserID: uuid.New(), Role: role, TokenType: config.AccessTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "petunia", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
	})
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func TestRequireRoleRestrictsRouteByJWTRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := strings.Repeat("s", 40)
	t.Setenv("JWT_SECRET", secret)
	router := gin.New()
	router.GET("/pets", Auth(), RequireRole("PET_OWNER"), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	for _, testCase := range []struct {
		role       string
		wantStatus int
	}{
		{role: "PET_OWNER", wantStatus: http.StatusNoContent},
		{role: "BUSINESS", wantStatus: http.StatusForbidden},
	} {
		request := httptest.NewRequest(http.MethodGet, "/pets", nil)
		request.Header.Set("Authorization", "Bearer "+roleToken(t, secret, testCase.role))
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != testCase.wantStatus {
			t.Errorf("role %s returned status %d, want %d", testCase.role, response.Code, testCase.wantStatus)
		}
	}
}
