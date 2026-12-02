// Package pointer is a minimal stub of go-azure-helpers' lang/pointer for the analyzer tests.
package pointer

func From[T any](input *T) (out T) { return out }

func To[T any](input T) *T { return &input }
