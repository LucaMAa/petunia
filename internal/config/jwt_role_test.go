package config

import (
	"testing"

	"github.com/google/uuid"
)

func TestGenerateAccessTokenForRolePreservesRoleClaim(t *testing.T) {
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("JWT_ROTATION_SECRETS", "")
	t.Setenv("JWT_ISSUER", "petunia")

	userID := uuid.New()
	token, err := GenerateAccessTokenForRole(userID, "SUPER_ADMIN")
	if err != nil {
		t.Fatalf("GenerateAccessTokenForRole() error = %v", err)
	}
	claims, err := ParseTokenOfType(token, AccessTokenType)
	if err != nil {
		t.Fatalf("ParseTokenOfType() error = %v", err)
	}
	if claims.UserID != userID || claims.Role != "SUPER_ADMIN" || claims.TokenType != AccessTokenType {
		t.Fatalf("unexpected claims: %#v", claims)
	}
}
