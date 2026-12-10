package pkg

import "golang.org/x/crypto/bcrypt"

// HashPassword 把明文密码加密为不可逆的哈希字符串
func HashPassword(plain string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword 校验明文密码和数据库里的哈希是否匹配
func CheckPassword(hash, plain string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
	return err == nil
}