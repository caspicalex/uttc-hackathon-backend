
package usecase

import (
	"database/sql"

	"uttc/db/dao"
	"uttc/db/model"
)

func SearchUserUsecase(db *sql.DB, user model.User) ([]model.User, error) {
	if err := user.Validate("name"); err != nil {
		return nil, err
	}

	users, err := dao.SearchUserDAO(db, user.Name)
	if err != nil {
		return nil, err
	}

	return users, nil
}

