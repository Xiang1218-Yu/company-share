package services

import (
	"company-share/internal/dto"
	"company-share/internal/repositories"
)

// StatsService 负责数据看板与个人统计。
type StatsService struct {
	commands *repositories.CommandRepository
	usage    *repositories.UsageRepository
}

func NewStatsService(commands *repositories.CommandRepository, usage *repositories.UsageRepository) *StatsService {
	return &StatsService{commands: commands, usage: usage}
}

// Dashboard 返回平台总览：指令数、使用次数、Top 指令、Top 分类。
// 所有统计都限定公开可见范围，保证与公开指令列表一致。
func (s *StatsService) Dashboard() (*dto.DashboardDTO, error) {
	totalCommands, err := s.commands.CountPublic()
	if err != nil {
		return nil, err
	}
	totalUsage, err := s.usage.CountAll()
	if err != nil {
		return nil, err
	}
	top, err := s.commands.TopByUseCount(10, true)
	if err != nil {
		return nil, err
	}
	topCmds := make([]dto.TopCommandDTO, 0, len(top))
	for _, c := range top {
		topCmds = append(topCmds, dto.TopCommandDTO{ID: c.ID, Title: c.Title, UseCount: c.UseCount})
	}
	topCats, err := s.commands.TopCategories(5)
	if err != nil {
		return nil, err
	}

	return &dto.DashboardDTO{
		VisibleOnly:   true,
		TotalCommands: totalCommands,
		TotalUsage:    totalUsage,
		TopCommands:   topCmds,
		TopCategories: topCats,
	}, nil
}

// My 返回某用户的个人使用统计。
func (s *StatsService) My(userID string) (*dto.MyStatsDTO, error) {
	total, err := s.usage.CountByUser(userID)
	if err != nil {
		return nil, err
	}
	success, err := s.usage.CountByUserAndStatus(userID, "success")
	if err != nil {
		return nil, err
	}
	failed, err := s.usage.CountByUserAndStatus(userID, "failed")
	if err != nil {
		return nil, err
	}
	recent, err := s.usage.FindByUser(userID, 20)
	if err != nil {
		return nil, err
	}
	return &dto.MyStatsDTO{
		TotalUsage:    total,
		SuccessCount: success,
		FailedCount:  failed,
		RecentUsage:  recent,
	}, nil
}
