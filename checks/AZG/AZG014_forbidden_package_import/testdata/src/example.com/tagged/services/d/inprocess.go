//go:build !slim

package d

import "example.com/tagged/heavy"

func start() { heavy.Everything() }
