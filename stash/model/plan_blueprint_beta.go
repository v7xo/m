package model

import (
	"fmt"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

type PlanBlueprintBeta struct {
	Driver       DriverSpec
	Origin       slocator.Locator
	Replications ReplicationList
	Snapshot     SnapshotSpec
	Parallelism  syncext.MaxDOP
}

var _ PlanBlueprint = PlanBlueprintBeta{}

func (PlanBlueprintBeta) IsPlanBlueprint() {}

func (v PlanBlueprintBeta) String() string {
	sb := &strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString(stringsext.TypeStringFor[PlanBlueprintBeta]())

	sb.WriteString(", driver: ")
	sb.WriteString(v.Driver.String())

	sb.WriteString(", origin: ")
	sb.WriteString(v.Origin.String())

	sb.WriteString(", parallelism: ")
	sb.WriteString(v.Parallelism.String())

	sb.WriteByte(')')

	return sb.String()
}

func (v PlanBlueprintBeta) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if err = v.Parallelism.Validate(); err != nil {
		return
	}

	if err = v.Snapshot.Validate(); err != nil {
		return fmt.Errorf("snapshot specification not valid; %w", err)
	}

	if err = v.Origin.Validate(); err != nil {
		return fmt.Errorf("origin locator not valid; %w", err)
	}

	if err = v.Replications.Validate(); err != nil {
		return fmt.Errorf("replications list not valid; %w", err)
	}

	if err = v.Driver.RequireFullnes(); err != nil {
		return fmt.Errorf("driver settings not valid; %w", err)
	}

	return nil
}
