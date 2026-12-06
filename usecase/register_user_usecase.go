
package usecase

import (
	"database/sql"

	"uttc/db/dao"
	"uttc/db/model"
	"github.com/oklog/ulid/v2"
)

func RegisterUserUsecase(db *sql.DB, user model.User) (string, error) {
	user.ID = ulid.Make().String()

	if err := user.Validate("name"); err != nil {
		return "", err
	}
	if err := user.Validate("age"); err != nil {
		return "", err
	}

	if err := dao.RegisterUserDAO(db, user); err != nil {
		return "", err
	}

	return user.ID, nil
}
