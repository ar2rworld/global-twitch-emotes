package globaltwitchemotes

import "strings"

func IsEmote(s string) bool {
	s = strings.ToLower(s)
	_, included := Emotes[s]
	return included
}
