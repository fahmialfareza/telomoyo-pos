package postgres

import "strings"

// likeEscaper escapes LIKE metacharacters so user input matches literally.
var likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

// likePrefix turns user input into a LIKE prefix pattern that matches the
// input literally. Without escaping, "%" and "_" in a search act as wildcards
// and defeat the prefix index. Use it with `ESCAPE '\'`.
func likePrefix(value string) string {
	return likeEscaper.Replace(value) + "%"
}
