package slocator

type Target interface {
	IsSLocatorTarget()

	Validate() error
	String() string
}
