package services

import (
	"errors"

	"company-share/internal/dto"
	"company-share/internal/models"
	"company-share/internal/repositories"
)

var (
	ErrCategoryNotFound = errors.New("分类不存在")
	ErrCategoryInUse    = errors.New("分类下仍有指令，无法删除")
)

// CategoryService 负责分类的业务规则。
type CategoryService struct {
	cats *repositories.CategoryRepository
}

func NewCategoryService(cats *repositories.CategoryRepository) *CategoryService {
	return &CategoryService{cats: cats}
}

func (s *CategoryService) List() ([]models.Category, error) {
	return s.cats.FindAll()
}

func (s *CategoryService) Create(req dto.CategoryRequest) (*models.Category, error) {
	c := &models.Category{Name: req.Name, Icon: req.Icon, SortOrder: req.SortOrder}
	if err := s.cats.Create(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *CategoryService) Update(id string, req dto.CategoryRequest) (*models.Category, error) {
	c, err := s.cats.FindByID(id)
	if err != nil {
		return nil, ErrCategoryNotFound
	}
	c.Name = req.Name
	c.Icon = req.Icon
	c.SortOrder = req.SortOrder
	if err := s.cats.Update(c); err != nil {
		return nil, err
	}
	return c, nil
}

// Delete 删除分类：若其下仍有指令则拒绝，避免孤立数据。
func (s *CategoryService) Delete(id string) error {
	if _, err := s.cats.FindByID(id); err != nil {
		return ErrCategoryNotFound
	}
	count, err := s.cats.CountCommands(id)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrCategoryInUse
	}
	return s.cats.Delete(id)
}
