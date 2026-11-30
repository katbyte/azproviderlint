package pkgpath

import "testing"

func TestAmong(t *testing.T) {
	t.Parallel()

	paths := []string{"example.com/mod/one", "example.com/mod/tree/..."}
	for pkg, want := range map[string]bool{
		"example.com/mod/one":        true,
		"example.com/mod/one/under":  false,
		"example.com/mod/oneother":   false,
		"example.com/mod/tree":       true,
		"example.com/mod/tree/under": true,
		"example.com/mod/treeother":  false,
		"example.com/mod":            false,
	} {
		if got := Among(pkg, paths); got != want {
			t.Errorf("Among(%q) = %t, want %t", pkg, got, want)
		}
	}

	if Among("example.com/mod/one", nil) {
		t.Error("nothing is among no paths")
	}
}
