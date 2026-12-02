package beta

import (
	"time"

	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/gocl/value/valonce"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner"
)

type RunState struct {
	Timestamp          time.Time
	OriginStorage      valonce.Of[*sresolver.Conn]
	SnapshotStorage    valonce.Of[*sresolver.Conn]
	OriginItems        valonce.Of[model.OriginItemInfoList]
	Blueprint          *model.PlanBlueprintBeta
	RunID              string
	ReplicationStorage []valonce.Of[*sresolver.Conn]
	Params             planrunner.Params
	Parallelism        syncext.MaxDOP
}
