package verification

// Source marker: CommandRepository.Search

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

// GET /api/v1/commands and GET /api/v1/search are public query entry points.
func TestPublicCommandQueryExcludesPrivateCommands(t *testing.T) {
	db := openVerificationDB(t, models.AllModels()...)
	catID, userID, _ := seedCommandContext(t, db)
	db.Create(newCommand("public", userID, catID, true))
	db.Create(newCommand("private", userID, catID, false))
	if err := db.Model(&models.Command{}).Where("id = ?", "private").Update("is_public", false).Error; err != nil {
		t.Fatal(err)
	}
	repo := repositories.NewCommandRepository(db)
	rows, total, err := repo.Search(repositories.CommandQuery{PublicOnly: true, Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(rows) != 1 || rows[0].ID != "public" {
		t.Fatalf("公开查询返回了错误范围: total=%d rows=%v", total, rows)
	}
}
