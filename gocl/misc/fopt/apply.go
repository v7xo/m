package fopt

import "fmt"

// Apply invokes specified options opts on target t.
func Apply[T any, TOption ~func(*T) error](t *T, opts ...TOption) error {
	for i := range opts {
		if opts[i] == nil {
			continue
		}

		if err := opts[i](t); err != nil {
			return fmt.Errorf("failed to apply options; %w", err)
		}
	}

	return nil
}
