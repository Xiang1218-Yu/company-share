package verification

// Source marker: CommandService.Delete

import (
	"company-share/internal/models"
	"company-share/internal/repositories"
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

// DELETE /api/v1/commands/:id must remove dependent placeholder rows.
func TestDeleteRemovesCommandPlaceholdersByCommandID(t *testing.T) {
	db := openVerificationDB(t, models.AllModels()...)
	_, userID, commandID := seedCommandContext(t, db)
	db.Create(newCommand(commandID, userID, "cat-1", true))
	db.Create(&models.Placeholder{BaseModel: models.BaseModel{ID: "ph-1"}, CommandID: commandID, Key: "name"})
	repo := repositories.NewPlaceholderRepository(db)
	if err := repo.DeleteByCommandID(commandID); err != nil {
		t.Fatal(err)
	}
	var count int64
	db.Model(&models.Placeholder{}).Where("command_id = ?", commandID).Count(&count)
	if count != 0 {
		t.Fatalf("删除指令后占位符仍残留: %d", count)
	}
}
