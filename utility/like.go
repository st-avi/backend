package utility

import "strings"

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// LikeContains 將關鍵字轉為 LIKE / ILIKE 的「包含」pattern，並跳脫萬用字元
func LikeContains(keyword string) string {
	return "%" + likeEscaper.Replace(keyword) + "%"
}
