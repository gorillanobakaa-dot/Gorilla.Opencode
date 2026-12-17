package styles

import "testing"

// Owner rule: only system messages are bold; the model's answer is normal weight.
func TestMarkdownStyleHasNoBold(t *testing.T) {
	c := generateMarkdownStyleConfig()
	prims := map[string]*bool{
		"Heading": c.Heading.Bold, "H1": c.H1.Bold, "H2": c.H2.Bold, "H3": c.H3.Bold,
		"H4": c.H4.Bold, "H5": c.H5.Bold, "H6": c.H6.Bold, "Strong": c.Strong.Bold,
		"LinkText": c.LinkText.Bold,
	}
	for n, b := range prims {
		if b != nil && *b {
			t.Errorf("%s is bold", n)
		}
	}
}
