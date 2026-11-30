// Package pkgpath matches a package against the import paths a rule's settings name.
package pkgpath

import (
	"slices"
	"strings"
)

// Among reports whether pkg is one of the paths the settings name. A path names one package, or with /... on the end that package and
// everything under it, as it would on the go command line.
func Among(pkg string, paths []string) bool {
	return slices.ContainsFunc(paths, func(path string) bool {
		dir, tree := strings.CutSuffix(path, "/...")

		return pkg == dir || (tree && strings.HasPrefix(pkg, dir+"/"))
	})
}
