package postgres

import "testing"

func TestLikePrefixEscapesWildcards(t *testing.T) {
	for input, want := range map[string]string{
		"01ARZ3": "01ARZ3%",
		"%":      `\%%`,
		"A_B":    `A\_B%`,
		`A\B`:    `A\\B%`,
		"":       "%",
	} {
		if got := likePrefix(input); got != want {
			t.Errorf("likePrefix(%q) = %q, want %q", input, got, want)
		}
	}
}
