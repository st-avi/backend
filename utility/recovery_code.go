package utility

import (
	"crypto/rand"
	"math/big"
	"strings"
)

const (
	RecoveryCodeCount    = 10                                // 每次產生的復原碼數量
	recoveryCodeLen      = 8                                 // 不含分隔線的長度，顯示為 xxxx-xxxx
	recoveryCodeAlphabet = "23456789abcdefghjkmnpqrstuvwxyz" // 排除容易混淆的 0/o、1/l/i
)

// GenRecoveryCodes 產生一組不重複的復原碼，回傳顯示用的原文與對應的 argon2id 雜湊
func GenRecoveryCodes() (codes, hashes []string, err error) {
	codes = make([]string, 0, RecoveryCodeCount)
	hashes = make([]string, 0, RecoveryCodeCount)
	seen := make(map[string]struct{}, RecoveryCodeCount)

	alphabetLen := big.NewInt(int64(len(recoveryCodeAlphabet)))
	for len(codes) < RecoveryCodeCount {
		var b strings.Builder
		for range recoveryCodeLen {
			n, err := rand.Int(rand.Reader, alphabetLen)
			if err != nil {
				return nil, nil, err
			}
			b.WriteByte(recoveryCodeAlphabet[n.Int64()])
		}
		raw := b.String()
		if _, ok := seen[raw]; ok {
			continue
		}
		seen[raw] = struct{}{}

		hash, err := HashSecret(raw)
		if err != nil {
			return nil, nil, err
		}
		codes = append(codes, raw[:recoveryCodeLen/2]+"-"+raw[recoveryCodeLen/2:])
		hashes = append(hashes, hash)
	}
	return codes, hashes, nil
}

// NormalizeRecoveryCode 轉小寫並去除 - 與空白，產生雜湊與比對前都要先正規化
func NormalizeRecoveryCode(code string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' || r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, strings.ToLower(code))
}

// CompareRecoveryCode 比對使用者輸入的復原碼與雜湊
func CompareRecoveryCode(input, hash string) bool {
	ok, err := VerifySecret(NormalizeRecoveryCode(input), hash)
	return err == nil && ok
}
