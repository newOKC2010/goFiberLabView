package middleware

import (
	"errors"
	"slices"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	loadEnv "view_lab/src/loadenv"
)

func extractToken(c *fiber.Ctx) string {
	if auth := c.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
		return auth[7:]
	}
	return ""
}

func validateJWT(token string) (*JWTdecode, error) {
	claims := &JWTdecode{}
	_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(loadEnv.LoadJWT().Secret), nil
	})
	if err != nil {
		return nil, err
	}
	return claims, nil
}

func roleAllowed(userRole string, allowedRoles []string) bool {
	return len(allowedRoles) == 0 || slices.Contains(allowedRoles, userRole)
}
