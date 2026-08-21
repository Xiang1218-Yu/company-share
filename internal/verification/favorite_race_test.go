package verification

// Source marker: FavoriteRepository.Toggle

import (
	"company-share/internal/models"
	"company-share/internal/repositories"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"sync"
	"testing"
)

func openVerificationDB(t *testing.T, modelsToMigrate ...any) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/verify.db?_busy_timeout=5000"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(modelsToMigrate...); err != nil {
		t.Fatal(err)
	}
	return db
}

// POST /api/v1/commands/:id/favorite must let concurrent requests create one favorite per command.
func TestConcurrentFavoriteToggleKeepsOneRecordPerCommand(t *testing.T) {
	db := openVerificationDB(t, models.Favorite{})
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	// SQLite 内存库只允许一个写连接，仍用两个真实 goroutine 和同步闸门模拟两个同时到达的请求。
	sqlDB.SetMaxOpenConns(4)
	repo := repositories.NewFavoriteRepository(db)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for _, commandID := range []string{"cmd-1", "cmd-2"} {
		wg.Add(1)
		go func(commandID string) {
			defer wg.Done()
			<-start
			_, _ = repo.Toggle("user-1", commandID)
		}(commandID)
	}
	close(start)
	wg.Wait()

	var count int64
	if err := db.Model(&models.Favorite{}).Where("user_id = ?", "user-1").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("并发收藏没有为不同指令保留独立关联: count=%d", count)
	}
}
