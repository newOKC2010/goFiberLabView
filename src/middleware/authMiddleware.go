package middleware

import (
	"database/sql"
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// AuthGuards ตรวจ JWT + token ใน DB + status + role
// ไม่ส่ง allowedRoles = ผ่านทุก role ที่ login แล้ว
func AuthGuards(db *sql.DB, allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, status, msg := authVerify(c, db, allowedRoles)
		if status != fiber.StatusOK {
			return c.Status(status).JSON(fiber.Map{"success": false, "message": msg})
		}
		c.Locals("user_view_lab", user)
		return c.Next()
	}
}

func authVerify(c *fiber.Ctx, db *sql.DB, allowedRoles []string) (*UserViewLabInfo, int, string) {
	token := extractToken(c)
	if token == "" {
		return nil, fiber.StatusUnauthorized, "ไม่พบ token"
	}

	claims, err := validateJWT(token)
	if err != nil {
		return nil, fiber.StatusUnauthorized, "token ไม่ถูกต้องหรือหมดอายุ"
	}

	if !verifyToken(db, claims.UserViewLabID, token) {
		return nil, fiber.StatusUnauthorized, "token หมดอายุหรือไม่ถูกต้อง"
	}

	user, err := getUserByID(db, claims.UserViewLabID)
	if err != nil {
		return nil, fiber.StatusUnauthorized, "ไม่พบผู้ใช้งาน"
	}
	if !user.Status {
		return nil, fiber.StatusForbidden, "บัญชีผู้ใช้ถูกระงับ"
	}
	if !roleAllowed(user.Role, allowedRoles) {
		return nil, fiber.StatusForbidden, "ไม่มีสิทธิ์เข้าถึง เฉพาะ " + strings.Join(allowedRoles, ", ") + " เท่านั้น"
	}
	return user, fiber.StatusOK, ""
}

func verifyToken(db *sql.DB, userID int64, token string) bool {
	var exists bool
	err := db.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM tokens_view_lab
		 WHERE user_view_lab_id = $1 AND token = $2 AND expires_at > $3)`,
		userID, token, time.Now(),
	).Scan(&exists)
	if err != nil {
		log.Printf("verifyToken userID=%d: %v", userID, err)
	}
	return err == nil && exists
}

func getUserByID(db *sql.DB, userID int64) (*UserViewLabInfo, error) {
	user := &UserViewLabInfo{}
	err := db.QueryRow(
		`SELECT id, cid, email, role, status FROM user_view_lab WHERE id = $1`, userID,
	).Scan(&user.ID, &user.CID, &user.Email, &user.Role, &user.Status)
	return user, err
}
