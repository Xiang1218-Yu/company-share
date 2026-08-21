package verification

// Source marker: StatsService.Dashboard

import (
	"company-share/internal/models"
	"company-share/internal/repositories"
	"company-share/internal/services"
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
	pub := public
	return &models.Command{BaseModel: models.BaseModel{ID: id}, Title: id, Content: "echo " + id, CategoryID: categoryID, CreatedBy: userID, IsPublic: &pub}
}

func seedCommandContext(t *testing.T, db *gorm.DB) (string, string, string) {
	t.Helper()
	catID, userID, commandID := "cat-1", "user-1", "cmd-1"
	db.Create(&models.Category{BaseModel: models.BaseModel{ID: catID}, Name: "general"})
	db.Create(&models.User{BaseModel: models.BaseModel{ID: userID}, Email: "user@example.com", PasswordHash: "x", Name: "User", Role: models.RoleMember})
	return catID, userID, commandID
}

// GET /api/v1/stats/dashboard must use the same public visibility scope as command lists.
func TestDashboardCountsOnlyPublicCommands(t *testing.T) {
	db := openVerificationDB(t, models.AllModels()...)
	catID, userID, _ := seedCommandContext(t, db)
	db.Create(newCommand("public-1", userID, catID, true))
	db.Create(newCommand("public-2", userID, catID, true))
	db.Create(newCommand("private", userID, catID, false))
	if err := db.Model(&models.Command{}).Where("id = ?", "public-1").Update("is_public", true).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&models.Command{}).Where("id = ?", "public-2").Update("is_public", true).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&models.Command{}).Where("id = ?", "private").Update("is_public", false).Error; err != nil {
		t.Fatal(err)
	}
	stats := services.NewStatsService(repositories.NewCommandRepository(db), repositories.NewUsageRepository(db))
	dashboard, err := stats.Dashboard()
	if err != nil {
		t.Fatal(err)
	}
	if dashboard.TotalCommands != 2 {
		t.Fatalf("看板公开指令总数错误: %d", dashboard.TotalCommands)
	}
}
