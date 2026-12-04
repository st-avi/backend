package utility

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"image/png"
	"strings"
	"time"

	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

// TotpCodeTTL 為一組 TOTP 碼可能被接受的最長時間（Validate 預設 Skew 1：前、當前、後各 30 秒）
const TotpCodeTTL = 90 * time.Second

// totpSecretPrefix 為加密後 secret 的版本前綴，日後換金鑰或演算法時可依前綴區分
const totpSecretPrefix = "v1:"

var totpAEAD cipher.AEAD

func init() {
	ctx := gctx.New()

	keyVar, err := gcfg.Instance().Get(ctx, "totp.encryptionKey")
	if err != nil {
		panic("totp.encryptionKey 讀取失敗: " + err.Error())
	}
	key, err := base64.StdEncoding.DecodeString(keyVar.String())
	if err != nil || len(key) != 32 {
		panic("totp.encryptionKey 必須是 base64 編碼的 32 bytes（可用 openssl rand -base64 32 產生）")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		panic("totp.encryptionKey 初始化失敗: " + err.Error())
	}
	totpAEAD, err = cipher.NewGCM(block)
	if err != nil {
		panic("totp.encryptionKey 初始化失敗: " + err.Error())
	}
}

func GenTotp(email string) (keySecret, base64QR string, err error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "Stavi",
		AccountName: email,
		Period:      30,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return "", "", err
	}

	// image -> png bytes -> base64
	img, err := key.Image(200, 200)
	if err != nil {
		return "", "", err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", "", err
	}
	base64QR = "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())

	return key.Secret(), base64QR, nil
}

// ValidateTotp 只檢查 TOTP 碼是否正確，不防重複使用；登入等流程請改用 logic 層的驗證函式
func ValidateTotp(code, secret string) bool {
	return totp.Validate(code, secret)
}

// EncryptTotpSecret 以 AES-256-GCM 加密 TOTP secret，回傳 v1:base64(nonce + ciphertext)
func EncryptTotpSecret(secret string) (string, error) {
	nonce := make([]byte, totpAEAD.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := totpAEAD.Seal(nonce, nonce, []byte(secret), nil)
	return totpSecretPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptTotpSecret 解密 EncryptTotpSecret 產生的字串
func DecryptTotpSecret(encrypted string) (string, error) {
	encoded, ok := strings.CutPrefix(encrypted, totpSecretPrefix)
	if !ok {
		return "", errors.New("TOTP secret 格式錯誤")
	}
	sealed, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", errors.New("TOTP secret 格式錯誤")
	}
	nonceSize := totpAEAD.NonceSize()
	if len(sealed) < nonceSize {
		return "", errors.New("TOTP secret 格式錯誤")
	}
	plain, err := totpAEAD.Open(nil, sealed[:nonceSize], sealed[nonceSize:], nil)
	if err != nil {
		return "", errors.New("TOTP secret 解密失敗")
	}
	return string(plain), nil
}
