package verification

// Source marker: CommandService.Create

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

// POST /api/v1/commands spans the command, tag, and placeholder repositories.
func TestCommandCreateRollsBackWhenRelationshipWriteFails(t *testing.T) {
	db := openVerificationDB(t, models.AllModels()...)
	catID, userID, _ := seedCommandContext(t, db)
	commands := repositories.NewCommandRepository(db)
	svc := services.NewCommandService(commands, repositories.NewCategoryRepository(db), repositories.NewTagRepository(db), repositories.NewPlaceholderRepository(db), repositories.NewUsageRepository(db), repositories.NewFavoriteRepository(db), repositories.NewAuditRepository(db), zap.NewNop())
	_, err := svc.Create(dto.CommandRequest{Title: "half", Content: "echo half", CategoryID: catID}, userID)
	if err == nil {
		t.Fatal("关联写入失败时不应返回成功")
	}
	var count int64
	db.Model(&models.Command{}).Where("title = ?", "half").Count(&count)
	if count != 0 {
		t.Fatalf("关联写入失败后残留主指令: %d", count)
	}
}
