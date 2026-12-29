package service

import (
	"time"

	"github.com/HBulgat/migration-demo-go/model"
	"github.com/HBulgat/migration-demo-go/repository"
)

type ProfileService struct {
	repo *repository.SeedStore
}

func NewProfileService(repo *repository.SeedStore) *ProfileService {
	return &ProfileService{repo: repo}
}

func (s *ProfileService) GetOldProfile(q model.ProfileQuery) (*model.UserProfileResp, error) {
	time.Sleep(10 * time.Millisecond)
	u := s.repo.FindUser(q.UserID, q.Region)
	return &model.UserProfileResp{
		UserID:    u.UserID,
		Nickname:  u.Nickname,
		Region:    u.Region,
		Level:     u.Level,
		Tags:      u.Tags,
		Timestamp: time.Now().UnixMilli(),
	}, nil
}

func (s *ProfileService) GetNewProfile(q model.ProfileQuery) (*model.UserProfileResp, error) {
	time.Sleep(5 * time.Millisecond)
	u := s.repo.FindUser(q.UserID, q.Region)
	level := u.Level
	if u.Region == "us" {
		level++ // Intentional diff for US users
	}
	return &model.UserProfileResp{
		UserID:    u.UserID,
		Nickname:  u.Nickname,
		Region:    u.Region,
		Level:     level,
		Tags:      u.Tags,
		Timestamp: time.Now().UnixMilli(),
	}, nil
}
