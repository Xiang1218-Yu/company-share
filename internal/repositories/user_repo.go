package repositories

import (
	"errors"
	"strings"

	"company-share/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

// UserRepository 仅负责用户表的持久化操作。
type UserRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) *UserRepository { return &UserRepository{db: db} }

func (r *UserRepository) Create(u *models.User) error {
	err := r.db.Create(u).Error
	if err != nil && isDuplicatedKeyError(err) {
		// 归一为 gorm.ErrDuplicatedKey，使上层无需关心底层驱动与 GORM TranslateError 开关。
		return errors.Join(gorm.ErrDuplicatedKey, err)
	}
	return err
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var u models.User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) FindByID(id string) (*models.User, error) {
	var u models.User
	if err := r.db.First(&u, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) Update(u *models.User) error {
	return r.db.Model(u).Updates(map[string]interface{}{
		"name":   u.Name,
		"avatar": u.Avatar,
	}).Error
}

func (r *UserRepository) Count() (int64, error) {
	var c int64
	err := r.db.Model(&models.User{}).Count(&c).Error
	return c, err
}

// isDuplicatedKeyError 识别唯一键冲突，不依赖 GORM 的 TranslateError 开关。
// 该开关在验证测试的 in-memory SQLite 上未启用，因此若仅靠 gorm.ErrDuplicatedKey
// 判定，测试中会复现“原始数据库错误透出”的回归。这里识别三种来源：
//  1. 驱动已翻译的 gorm.ErrDuplicatedKey（TranslateError 开启时）；
//  2. SQLite 的 "UNIQUE constraint failed" 文本；
//  3. Postgres 的 *pgconn.PgError 且 SQLSTATE 为 23505（unique_violation）。
func isDuplicatedKeyError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "unique constraint failed") {
		return true
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return true
	}
	return false
}
