package model

import (
	"strings"
	"testing"
)

func TestUserValidate(t *testing.T) {
	validName := "taro"
	emptyName := ""
	name50 := strings.Repeat("あ", 50)
	name51 := strings.Repeat("あ", 51)

	age19, age20, age40, age80, age81 := 19, 20, 40, 80, 81

	// テストケース
	tests := []struct {
		name    string
		user    User
		wantErr bool
	}{
		{
			name: "正常なユーザー",
			user: User{Name: validName, Age: age40},
			wantErr: false,
		},
		{
			name: "名前が空",
			user: User{Name: emptyName, Age: age40},
			wantErr: true,
		},
		{
			name: "名前が50文字",
			user: User{Name: name50, Age: age40},
			wantErr: false,
		},
		{
			name: "名前が51文字",
			user: User{Name: name51, Age: age40},
			wantErr: true,
		},
		{
			name: "年齢が19歳",
			user: User{Name: validName, Age: age19},
			wantErr: true,
		},
		{
			name: "年齢が20歳",
			user: User{Name: validName, Age: age20},
			wantErr: false,
		},
		{
			name: "年齢が80歳",
			user: User{Name: validName, Age: age80},
			wantErr: false,
		},
		{
			name: "年齢が81歳",
			user: User{Name: validName, Age: age81},
			wantErr: true,
		},
	}

	// 各テストケースを実行
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.user.Validate()
			if tt.wantErr && err == nil {
				t.Errorf("nil instead of error, err=%v", err)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("no error instead of err=%v", err)
			}
		})
	}
}

// 出力
// === RUN   TestUserValidate
// === RUN   TestUserValidate/正常なユーザー
// === RUN   TestUserValidate/名前が空
// === RUN   TestUserValidate/名前が50文字
// === RUN   TestUserValidate/名前が51文字
// === RUN   TestUserValidate/年齢が19歳
// === RUN   TestUserValidate/年齢が20歳
// === RUN   TestUserValidate/年齢が80歳
// === RUN   TestUserValidate/年齢が81歳
// --- PASS: TestUserValidate (0.00s)
//     --- PASS: TestUserValidate/正常なユーザー (0.00s)
//     --- PASS: TestUserValidate/名前が空 (0.00s)
//     --- PASS: TestUserValidate/名前が50文字 (0.00s)
//     --- PASS: TestUserValidate/名前が51文字 (0.00s)
//     --- PASS: TestUserValidate/年齢が19歳 (0.00s)
//     --- PASS: TestUserValidate/年齢が20歳 (0.00s)
//     --- PASS: TestUserValidate/年齢が80歳 (0.00s)
//     --- PASS: TestUserValidate/年齢が81歳 (0.00s)
// PASS
// ok  	uttc/db/model	0.728s
