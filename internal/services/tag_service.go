package services

import "company-share/internal/repositories"

// TagService 负责标签的查询。
type TagService struct{ tags *repositories.TagRepository }

func NewTagService(tags *repositories.TagRepository) *TagService {
	return &TagService{tags: tags}
}

func (s *TagService) List() (interface{}, error) {
	return s.tags.FindAll()
}
