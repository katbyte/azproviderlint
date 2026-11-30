// Package onlyslim is imported by nothing in the build without the tag.
package onlyslim

import "example.com/tagged/heavy"

func Run() { heavy.Everything() }
