package polynamespace

import "rn.m.vo7.io/vo7io/m/gocl/value/poly"

type (
	ReportDetail struct {
		_ poly.Namespace[poly.AsTag] `polynamespace:"stash/report_detail/"`
	}

	PlanService struct {
		_ poly.Namespace[poly.AsTag] `polynamespace:"stash/service/plan/"`
	}

	Blueprint struct {
		_ poly.Namespace[poly.AsTag] `polynamespace:"stash/blueprint/"`
	}

	RetentionPolicy struct {
		_ poly.Namespace[poly.AsTag] `polynamespace:"stash/retention_policy/"`
	}
)

func (Blueprint) IsPolyContractNamespaceLocator()       {}
func (PlanService) IsPolyContractNamespaceLocator()     {}
func (ReportDetail) IsPolyContractNamespaceLocator()    {}
func (RetentionPolicy) IsPolyContractNamespaceLocator() {}
