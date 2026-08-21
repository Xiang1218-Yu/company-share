package verification

// Source marker: JWTManager.Parse

import (
	"company-share/internal/models"
	"company-share/internal/utils"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"testing"
)

func openVerificationDB(t *testing.T, modelsToMigrate ...any) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:verify-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(modelsToMigrate...); err != nil {
		t.Fatal(err)
	}
	return db
}

func newCommand(id, userID, categoryID string, public bool) *models.Command {
	return &models.Command{BaseModel: models.BaseModel{ID: id}, Title: id, Content: "echo " + id, CategoryID: categoryID, CreatedBy: userID, IsPublic: public}
}

func seedCommandContext(t *testing.T, db *gorm.DB) (string, string, string) {
	t.Helper()
	catID, userID, commandID := "cat-1", "user-1", "cmd-1"
	db.Create(&models.Category{BaseModel: models.BaseModel{ID: catID}, Name: "general"})
	db.Create(&models.User{BaseModel: models.BaseModel{ID: userID}, Email: "user@example.com", PasswordHash: "x", Name: "User", Role: models.RoleMember})
	return catID, userID, commandID
}

// Protected command routes use middleware.Auth and must accept only the configured HMAC algorithm.
func TestJWTRejectsUnexpectedHMACVariant(t *testing.T) {
	manager := utils.NewJWTManager("secret", 1)
	token := jwt.NewWithClaims(jwt.SigningMethodHS384, utils.NewClaims("u1", "u@example.com", "member", 1))
	raw, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Parse(raw); err == nil {
		t.Fatal("非预期 HMAC 算法的令牌不应通过认证")
	}
}
