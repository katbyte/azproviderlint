//go:build !slim

package framework

import "example.com/tagged/heavy"

func start() { heavy.Everything() }
