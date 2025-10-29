package stringfmt

import (
	"strings"
	"unicode"
)

// StrCover 大写转成小写，小写转成大写
func StrCover(s string) string {
	var builder strings.Builder
	for _, r := range s {
		if unicode.IsUpper(r) {
			builder.WriteRune(unicode.ToLower(r))
		} else if unicode.IsLower(r) {
			builder.WriteRune(unicode.ToUpper(r))
		} else {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}
