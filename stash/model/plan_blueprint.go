package model

type PlanBlueprint interface {
	IsPlanBlueprint()

	Validate() error
	String() string
}
