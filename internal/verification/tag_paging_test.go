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

// GET /api/v1/commands?tag=... must keep JOIN, Count, and pagination consistent.
func TestTagSearchKeepsCountAndPageConsistent(t *testing.T) {
	db := openVerificationDB(t, models.AllModels()...)
	catID, userID, commandID := seedCommandContext(t, db)
	db.Create(newCommand(commandID, userID, catID, true))
	tag := &models.Tag{BaseModel: models.BaseModel{ID: "tag-1"}, Name: "ops"}
	db.Create(tag)
	tags := repositories.NewTagRepository(db)
	if err := tags.ReplaceCommandTags(commandID, []string{tag.ID}); err != nil {
		t.Fatal(err)
	}
	if err := tags.ReplaceCommandTags(commandID, []string{tag.ID}); err != nil {
		t.Fatal(err)
	}
	commands := repositories.NewCommandRepository(db)
	rows, total, err := commands.Search(repositories.CommandQuery{TagID: tag.ID, Page: 1, PageSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(rows) != 1 {
		t.Fatalf("标签分页统计不一致: total=%d rows=%d", total, len(rows))
	}
}
