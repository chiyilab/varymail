// Package secretbox 邮箱凭据的对称加密存储：AES-256-GCM，密文带 "enc:" 前缀存库，
// 无前缀的历史明文数据原样返回，兼容存量记录。
//
// 密钥来源同 JWT：设置了 MAILBOX_ENC_KEY 就用它（任意长度，SHA-256 派生成 32 字节），
// 未设置时回退到源码里硬编码的 32 字节默认密钥。生产环境建议配置 MAILBOX_ENC_KEY，
// 这样即便源码/二进制泄露，密钥仍在环境里，加密不会被绕过。
package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"os"
	"strings"
	"sync"
)

// defaultKey 未配置 MAILBOX_ENC_KEY 时使用的硬编码 AES-256 默认密钥。
var defaultKey = []byte{
	0x9e, 0x33, 0x08, 0x23, 0x80, 0xf3, 0xfe, 0x40,
	0x87, 0xf8, 0xf2, 0xab, 0x7b, 0x44, 0xd6, 0xef,
	0x52, 0x60, 0xff, 0xd3, 0xad, 0x42, 0x90, 0xae,
	0x9d, 0x8d, 0xd3, 0xc0, 0x44, 0x00, 0xe2, 0x12,
}

const prefix = "enc:"

var (
	keyOnce sync.Once
	key     []byte
)

// loadKey 惰性加载密钥：优先 MAILBOX_ENC_KEY（SHA-256 派生 32 字节），否则用默认密钥。
func loadKey() []byte {
	keyOnce.Do(func() {
		if v := os.Getenv("MAILBOX_ENC_KEY"); v != "" {
			sum := sha256.Sum256([]byte(v))
			key = sum[:]
			return
		}
		key = defaultKey
	})
	return key
}

// Encrypt AES-GCM 加密并 base64 编码，空串原样返回。
func Encrypt(plain string) string {
	if plain == "" {
		return ""
	}
	gcm, err := newGCM()
	if err != nil {
		return plain
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return plain
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return prefix + base64.StdEncoding.EncodeToString(sealed)
}

// Decrypt 解密带前缀的密文；无前缀或解密失败时原样返回（视为历史明文）。
func Decrypt(stored string) string {
	if !strings.HasPrefix(stored, prefix) {
		return stored
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, prefix))
	if err != nil {
		return stored
	}
	gcm, err := newGCM()
	if err != nil || len(raw) < gcm.NonceSize() {
		return stored
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return stored
	}
	return string(plain)
}

// HashToken 计算高熵令牌（如 API Key）的 SHA-256 十六进制摘要，
// 用于哈希存储与等值查询，不可逆。
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newGCM() (cipher.AEAD, error) {
	block, err := aes.NewCipher(loadKey())
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

