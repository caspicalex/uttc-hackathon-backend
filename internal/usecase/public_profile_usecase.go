package usecase

import (
	"context"
	"strings"

	"uttc/hackathon/internal/dao"
	"uttc/hackathon/internal/model"
)

type PublicProfileService interface {
	GetPublicProfileUsecase(ctx context.Context, userID, viewerID string) (model.PublicUserProfile, error)
	FollowUserUsecase(ctx context.Context, followerID, followeeID string) (model.FollowStatus, error)
	UnfollowUserUsecase(ctx context.Context, followerID, followeeID string) (model.FollowStatus, error)
}

type publicProfileUsecase struct {
	repository dao.PublicProfileRepository
}

func NewPublicProfileService(repo dao.PublicProfileRepository) PublicProfileService {
	return &publicProfileUsecase{repository: repo}
}

func (s *publicProfileUsecase) GetPublicProfileUsecase(ctx context.Context, userID, viewerID string) (model.PublicUserProfile, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return model.PublicUserProfile{}, model.ErrInvalid
	}
	return s.repository.GetPublicProfileDAO(ctx, userID, strings.TrimSpace(viewerID))
}

func (s *publicProfileUsecase) FollowUserUsecase(ctx context.Context, followerID, followeeID string) (model.FollowStatus, error) {
	followeeID = strings.TrimSpace(followeeID)
	if followeeID == "" || followerID == "" || followerID == followeeID {
		return model.FollowStatus{}, model.ErrInvalid
	}
	count, err := s.repository.FollowUserDAO(ctx, followerID, followeeID)
	if err != nil {
		return model.FollowStatus{}, err
	}
	return model.FollowStatus{FollowerCount: count, IsFollowing: true}, nil
}

func (s *publicProfileUsecase) UnfollowUserUsecase(ctx context.Context, followerID, followeeID string) (model.FollowStatus, error) {
	followeeID = strings.TrimSpace(followeeID)
	if followeeID == "" || followerID == "" || followerID == followeeID {
		return model.FollowStatus{}, model.ErrInvalid
	}
	count, err := s.repository.UnfollowUserDAO(ctx, followerID, followeeID)
	if err != nil {
		return model.FollowStatus{}, err
	}
	return model.FollowStatus{FollowerCount: count, IsFollowing: false}, nil
}
