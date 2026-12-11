package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"uttc/hackathon/internal/model"
)

type UserRepository interface {
	RegisterDAO(context.Context, model.User) error
	FindByEmailDAO(context.Context, string) (model.User, error)
	CreateSessionDAO(context.Context, string, string, time.Time) error
	FindBySessionHashDAO(context.Context, string) (model.User, error)
	UpdateAvatarDAO(context.Context, string, string) error
	GetShippingAddressDAO(context.Context, string) (model.ShippingAddress, error)
	SaveShippingAddressDAO(context.Context, string, model.ShippingAddress) error
	GetReadReceiptsEnabledDAO(context.Context, string) (bool, error)
	UpdateReadReceiptsEnabledDAO(context.Context, string, bool) error
	GetUserPreferencesDAO(context.Context, string) (model.UserPreferences, error)
	UpdateUserPreferencesDAO(context.Context, string, model.UserPreferences) error
}

type userDAO struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userDAO{db: db}
}

func (r *userDAO) RegisterDAO(ctx context.Context, user model.User) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO users (id, email, password_hash, username)
		VALUES (?, ?, ?, ?)`,
		user.ID, user.Email, string(user.PasswordHash), user.Username,
	)
	if err != nil {
		var mysqlErr *mysqlDriver.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return fmt.Errorf("%w: email already registered", model.ErrConflict)
		}
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (r *userDAO) FindByEmailDAO(ctx context.Context, email string) (model.User, error) {
	var user model.User
	var avatarData sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, username, avatar_data FROM users WHERE email = ?`,
		email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Username, &avatarData)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, model.ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("select user by email: %w", err)
	}
	if avatarData.Valid {
		user.AvatarData = avatarData.String
	}
	return user, nil
}

func (r *userDAO) CreateSessionDAO(ctx context.Context, tokenHash, userID string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES (?, ?, ?)`,
		tokenHash, userID, expiresAt.UTC(),
	)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

func (r *userDAO) FindBySessionHashDAO(ctx context.Context, tokenHash string) (model.User, error) {
	var user model.User
	err := r.db.QueryRowContext(ctx,
		`SELECT u.id, u.email, u.username FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > UTC_TIMESTAMP()`,
		tokenHash,
	).Scan(&user.ID, &user.Email, &user.Username)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, model.ErrUnauthorized
	}
	if err != nil {
		return model.User{}, fmt.Errorf("select session user: %w", err)
	}
	_, _ = r.db.ExecContext(ctx, `UPDATE users SET last_active_at = UTC_TIMESTAMP() WHERE id = ?`, user.ID)
	return user, nil
}

func (r *userDAO) UpdateAvatarDAO(ctx context.Context, userID, avatarData string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET avatar_data = NULLIF(?, '') WHERE id = ?`,
		avatarData, userID,
	)
	if err != nil {
		return fmt.Errorf("update user avatar: %w", err)
	}
	return nil
}

func (r *userDAO) GetShippingAddressDAO(ctx context.Context, userID string) (model.ShippingAddress, error) {
	var address model.ShippingAddress
	var addressLine2 sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT recipient_name, postal_code, prefecture, city, address_line1, address_line2, phone_number
		FROM user_addresses WHERE user_id = ?`,
		userID,
	).Scan(
		&address.RecipientName,
		&address.PostalCode,
		&address.Prefecture,
		&address.City,
		&address.AddressLine1,
		&addressLine2,
		&address.PhoneNumber,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ShippingAddress{}, nil
	}
	if err != nil {
		return model.ShippingAddress{}, fmt.Errorf("select user shipping address: %w", err)
	}
	if addressLine2.Valid {
		address.AddressLine2 = addressLine2.String
	}
	return address, nil
}

func (r *userDAO) SaveShippingAddressDAO(ctx context.Context, userID string, address model.ShippingAddress) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO user_addresses (
			user_id, recipient_name, postal_code, prefecture, city, address_line1, address_line2, phone_number
		) VALUES (?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?)
		ON DUPLICATE KEY UPDATE
			recipient_name = VALUES(recipient_name),
			postal_code = VALUES(postal_code),
			prefecture = VALUES(prefecture),
			city = VALUES(city),
			address_line1 = VALUES(address_line1),
			address_line2 = VALUES(address_line2),
			phone_number = VALUES(phone_number)`,
		userID,
		address.RecipientName,
		address.PostalCode,
		address.Prefecture,
		address.City,
		address.AddressLine1,
		address.AddressLine2,
		address.PhoneNumber,
	)
	if err != nil {
		return fmt.Errorf("save user shipping address: %w", err)
	}
	return nil
}


func (r *userDAO) GetReadReceiptsEnabledDAO(ctx context.Context, userID string) (bool, error) {
	var enabled bool
	err := r.db.QueryRowContext(ctx,
		`SELECT send_read_receipts FROM users WHERE id = ?`,
		userID,
	).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return false, model.ErrNotFound
	}
	if err != nil {
		return false, fmt.Errorf("select read receipt preference: %w", err)
	}
	return enabled, nil
}

func (r *userDAO) UpdateReadReceiptsEnabledDAO(ctx context.Context, userID string, enabled bool) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET send_read_receipts = ? WHERE id = ?`,
		enabled, userID,
	)
	if err != nil {
		return fmt.Errorf("update read receipt preference: %w", err)
	}
	return nil
}

func (r *userDAO) GetUserPreferencesDAO(ctx context.Context, userID string) (model.UserPreferences, error) {
	var prefs model.UserPreferences
	var scheduleNote, faqNote sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT send_read_receipts, ai_auto_reply_enabled, ai_share_schedule_enabled,
			ai_schedule_note, ai_faq_note,
			no_pets, non_smoker, instant_buy_policy, price_negotiation_policy
		FROM users WHERE id = ?`,
		userID,
	).Scan(
		&prefs.SendReadReceipts,
		&prefs.AIAutoReplyEnabled,
		&prefs.AIShareScheduleEnabled,
		&scheduleNote,
		&faqNote,
		&prefs.NoPets,
		&prefs.NonSmoker,
		&prefs.InstantBuyPolicy,
		&prefs.PriceNegotiationPolicy,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.UserPreferences{}, model.ErrNotFound
	}
	if err != nil {
		return model.UserPreferences{}, fmt.Errorf("select user preferences: %w", err)
	}
	if scheduleNote.Valid {
		prefs.AIScheduleNote = scheduleNote.String
	}
	if faqNote.Valid {
		prefs.AIFAQNote = faqNote.String
	}
	return prefs, nil
}

func (r *userDAO) UpdateUserPreferencesDAO(ctx context.Context, userID string, prefs model.UserPreferences) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET
			send_read_receipts = ?,
			ai_auto_reply_enabled = ?,
			ai_share_schedule_enabled = ?,
			ai_schedule_note = NULLIF(?, ''),
			ai_faq_note = NULLIF(?, ''),
			no_pets = ?,
			non_smoker = ?,
			instant_buy_policy = ?,
			price_negotiation_policy = ?
		WHERE id = ?`,
		prefs.SendReadReceipts,
		prefs.AIAutoReplyEnabled,
		prefs.AIShareScheduleEnabled,
		prefs.AIScheduleNote,
		prefs.AIFAQNote,
		prefs.NoPets,
		prefs.NonSmoker,
		prefs.InstantBuyPolicy,
		prefs.PriceNegotiationPolicy,
		userID,
	)
	if err != nil {
		return fmt.Errorf("update user preferences: %w", err)
	}
	return nil
}
