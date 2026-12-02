package model

type RetentionPolicy interface {
	IsRetentionPolicy()

	// IsDisabled indicates whether this policy disabled (must not be applied).
	// If disabled, then no any retention/deletion actions taken.
	IsDisabled() bool
	Validate() error
	String() string
}
