package verification

// Source marker: AuthService.Register

import (
	"company-share/internal/dto"
	"company-share/internal/models"
	"company-share/internal/repositories"
	"company-share/internal/services"
	"company-share/internal/utils"
	"errors"
	"go.uber.org/zap"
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

// POST /api/v1/auth/register and POST /api/v1/auth/login share one email identity.
func TestRegisterNormalizesEmailBeforeConflictCheck(t *testing.T) {
	db := openVerificationDB(t, models.User{})
	users := repositories.NewUserRepository(db)
	svc := services.NewAuthService(users, utils.NewJWTManager("secret", 1), zap.NewNop())
	req := dto.RegisterRequest{Email: "USER@Example.COM", Password: "password", Name: "User"}
	if _, err := svc.Register(req); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Register(req)
	if !errors.Is(err, services.ErrEmailExists) {
		t.Fatalf("重复邮箱没有返回统一冲突错误: %v", err)
	}
}
