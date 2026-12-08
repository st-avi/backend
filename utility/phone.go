package utility

import "strings"

// NormalizePhoneNumber 正規化電話號碼：去除前後空白與開頭的 0（國內長途字首）
func NormalizePhoneNumber(phone string) string {
	return strings.TrimLeft(strings.TrimSpace(phone), "0")
}
