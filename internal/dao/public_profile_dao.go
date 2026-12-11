package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"uttc/hackathon/internal/model"
)

type PublicProfileRepository interface {
	GetPublicProfileDAO(ctx context.Context, userID, viewerID string) (model.PublicUserProfile, error)
	FollowUserDAO(ctx context.Context, followerID, followeeID string) (int, error)
	UnfollowUserDAO(ctx context.Context, followerID, followeeID string) (int, error)
}

type publicProfileDAO struct {
	db *sql.DB
}

func NewPublicProfileRepository(db *sql.DB) PublicProfileRepository {
	return &publicProfileDAO{db: db}
}

func (r *publicProfileDAO) GetPublicProfileDAO(ctx context.Context, userID, viewerID string) (model.PublicUserProfile, error) {
	var profile model.PublicUserProfile
	var avatarData sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT id, username, avatar_data, created_at,
			no_pets, non_smoker, instant_buy_policy, price_negotiation_policy
		FROM users WHERE id = ?`,
		userID,
	).Scan(
		&profile.ID, &profile.Username, &avatarData, &profile.CreatedAt,
		&profile.NoPets, &profile.NonSmoker, &profile.InstantBuyPolicy, &profile.PriceNegotiationPolicy,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.PublicUserProfile{}, model.ErrNotFound
	}
	if err != nil {
		return model.PublicUserProfile{}, fmt.Errorf("select public user: %w", err)
	}
	if avatarData.Valid {
		profile.AvatarData = avatarData.String
	}

	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_follows WHERE followee_id = ?`,
		userID,
	).Scan(&profile.FollowerCount); err != nil {
		return model.PublicUserProfile{}, fmt.Errorf("count followers: %w", err)
	}
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_follows WHERE follower_id = ?`,
		userID,
	).Scan(&profile.FollowingCount); err != nil {
		return model.PublicUserProfile{}, fmt.Errorf("count following: %w", err)
	}

	if viewerID != "" && viewerID != userID {
		var exists int
		err := r.db.QueryRowContext(ctx,
			`SELECT 1 FROM user_follows WHERE follower_id = ? AND followee_id = ? LIMIT 1`,
			viewerID, userID,
		).Scan(&exists)
		if err == nil {
			profile.IsFollowing = true
		} else if !errors.Is(err, sql.ErrNoRows) {
			return model.PublicUserProfile{}, fmt.Errorf("check follow status: %w", err)
		}
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT `+productColumns+` FROM items i `+
			productJoins+` WHERE i.seller_id = ?
		ORDER BY i.created_at DESC`,
		userID,
	)
	if err != nil {
		return model.PublicUserProfile{}, fmt.Errorf("list public seller products: %w", err)
	}
	defer rows.Close()

	items, err := collectProducts(rows)
	if err != nil {
		return model.PublicUserProfile{}, err
	}
	profile.Items = items
	profile.ListingCount = len(items)
	for _, item := range items {
		if item.SoldStatus == model.ItemStatusSold {
			profile.SoldCount++
		}
	}
	profile.ReviewCount = profile.SoldCount
	if profile.SoldCount > 0 {
		profile.Rating = 4.9
	} else {
		profile.Rating = 5.0
	}
	return profile, nil
}

func (r *publicProfileDAO) FollowUserDAO(ctx context.Context, followerID, followeeID string) (int, error) {
	var exists int
	err := r.db.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ?`, followeeID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, model.ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("check follow target: %w", err)
	}

	_, err = r.db.ExecContext(ctx,
		`INSERT IGNORE INTO user_follows (follower_id, followee_id) VALUES (?, ?)`,
		followerID, followeeID,
	)
	if err != nil {
		return 0, fmt.Errorf("insert user follow: %w", err)
	}
	return r.countFollowers(ctx, followeeID)
}

func (r *publicProfileDAO) UnfollowUserDAO(ctx context.Context, followerID, followeeID string) (int, error) {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM user_follows WHERE follower_id = ? AND followee_id = ?`,
		followerID, followeeID,
	)
	if err != nil {
		return 0, fmt.Errorf("delete user follow: %w", err)
	}
	return r.countFollowers(ctx, followeeID)
}

func (r *publicProfileDAO) countFollowers(ctx context.Context, userID string) (int, error) {
	var count int
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_follows WHERE followee_id = ?`,
		userID,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("count followers: %w", err)
	}
	return count, nil
}
