package password

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

/* testdata の password を <username>passwordに設定する
Unit Test ではなく, demo 用に各人の password hash を知るために使用 */
func GenerateHash() {
	users := []string{
		"mii", "haru", "ao", "yuki", "nana", "kei",
		"ren", "hana", "sora", "riku", "yua", "kaito",
		"mio", "taku", "rin", "daiki", "sakura", "sho",
	}
	for _, name := range users {
		pw := name + "password" // 例: daikipassword
		hash, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%-8s -> %s\n", name, string(hash))
	}
}
