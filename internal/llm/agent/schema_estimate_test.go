package agent

import "testing"

func TestAddedSchemaTokens(t *testing.T) {
	for _, c := range []struct{ sent, next, want int }{
		{0, 500, 0},
		{500, 500, 0},
		{500, 300, 0},
		{500, 900, 400},
	} {
		if got := addedSchemaTokens(c.sent, c.next); got != c.want {
			t.Errorf("addedSchemaTokens(%d, %d) = %d, want %d", c.sent, c.next, got, c.want)
		}
	}
}
