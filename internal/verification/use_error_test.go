package verification

// Source marker: CommandService.RecordUse

import (
	"company-share/internal/dto"
	"company-share/internal/models"
	"company-share/internal/repositories"
	"company-share/internal/services"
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

// POST /api/v1/commands/:id/use must not record failed rendering as success.
func TestUseWithMissingPlaceholderReturnsErrorWithoutUsage(t *testing.T) {
	db := openVerificationDB(t, models.AllModels()...)
	catID, userID, commandID := seedCommandContext(t, db)
	cmd := newCommand(commandID, userID, catID, true)
	cmd.Content = "echo {{name}}"
	db.Create(cmd)
	db.Create(&models.Placeholder{BaseModel: models.BaseModel{ID: "ph-1"}, CommandID: commandID, Key: "name"})
	svc := services.NewCommandService(repositories.NewCommandRepository(db), repositories.NewCategoryRepository(db), repositories.NewTagRepository(db), repositories.NewPlaceholderRepository(db), repositories.NewUsageRepository(db), repositories.NewFavoriteRepository(db), repositories.NewAuditRepository(db), zap.NewNop())
	if _, err := svc.RecordUse(commandID, userID, dto.UseRequest{}); err == nil {
		t.Fatal("缺少占位符参数时应返回渲染错误")
	}
	var count int64
	db.Model(&models.CommandUsage{}).Where("command_id = ?", commandID).Count(&count)
	if count != 0 {
		t.Fatalf("渲染失败请求被记录为成功使用: %d", count)
	}
}
