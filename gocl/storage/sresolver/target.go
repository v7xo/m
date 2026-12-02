package sresolver

import "rn.m.vo7.io/vo7io/m/gocl/storage/slocator"

// Target represents storage connection backend stack item (see also [slocator.Target], [slocator.Locator]).
type Target interface {
	IsSResolverTarget()

	Locator() slocator.Locator
	Backend() Target
	String() string
}
