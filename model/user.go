package model

import (
	"unicode/utf8"
	"errors"
)

type User struct {
	ID   string
	Name string
	Age  int
}

// ユーザー登録前の入力値のバリデーション
// 葉ノードに位置するファイルであるため, Error の理由を定義する形とした
func (u User) Validate(target string) error {
    if target == "name" {
        if u.Name == "" || utf8.RuneCountInString(u.Name) > 50 {
            return errors.New("invalid name")
        }
    } else if target == "age" {
        if u.Age < 20 || u.Age > 80 {
            return errors.New("invalid age")
        }
    } else {
        return errors.New("invalid target")
    }
    return nil
}
