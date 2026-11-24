// Package password 负责密码的加密和校验
//
// 新密码统一用 bcrypt 加密：每次加密都带随机盐，无法从结果反推出原密码。
//
// 旧版本的加密方式有问题：md5.Sum([]byte(pw)) 的写法实际上是“在明文后面拼一段固定哈希”，
// 数据库里存的等于“明文的十六进制 + 固定后缀”，可以直接还原出原密码。
// 为了让老用户还能登录，这里保留了旧格式的校验，登录成功后会自动升级为 bcrypt。
package password

import (
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// 旧版本使用的固定盐，只用于识别和迁移旧密码，新代码不要再用
const legacySecret = "quboyu"

// Hash 用 bcrypt 加密密码
func Hash(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// IsBcrypt 判断存储的值是否已经是 bcrypt 格式
func IsBcrypt(stored string) bool {
	return strings.HasPrefix(stored, "$2a$") || strings.HasPrefix(stored, "$2b$") || strings.HasPrefix(stored, "$2y$")
}

// Verify 校验密码。needUpgrade 为 true 表示存的是旧格式，调用方应该在登录成功后重新加密保存
func Verify(stored, plain string) (ok bool, needUpgrade bool) {
	if IsBcrypt(stored) {
		return bcrypt.CompareHashAndPassword([]byte(stored), []byte(plain)) == nil, false
	}
	legacy := legacyHash(plain)
	ok = subtle.ConstantTimeCompare([]byte(stored), []byte(legacy)) == 1
	return ok, ok
}

// RecoverLegacy 从旧格式里取出原密码，只给一次性迁移脚本使用
func RecoverLegacy(stored string) (string, bool) {
	suffix := legacySuffix()
	if IsBcrypt(stored) || !strings.HasSuffix(stored, suffix) {
		return "", false
	}
	raw, err := hex.DecodeString(strings.TrimSuffix(stored, suffix))
	if err != nil || len(raw) == 0 {
		return "", false
	}
	return string(raw), true
}

// 旧版本的“加密”：明文 + md5(legacySecret)，再整体转成十六进制
func legacyHash(plain string) string {
	h := md5.New()
	h.Write([]byte(legacySecret))
	return hex.EncodeToString(h.Sum([]byte(plain)))
}

func legacySuffix() string {
	h := md5.New()
	h.Write([]byte(legacySecret))
	return hex.EncodeToString(h.Sum(nil))
}
