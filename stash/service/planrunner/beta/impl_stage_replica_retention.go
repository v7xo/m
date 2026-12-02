package beta

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/stash/report"
)

func (s *impl) runStageReplicaRetention(ctx context.Context, st *RunState, rep *report.Stage) error {
	ctx, originItems, err := s.discoverOriginItems(ctx, st)
	if err != nil {
		return err
	}

	if len(originItems) == 0 {
		s.Log().Warn(ctx).Msg("no need to run replica retention, no origin items")
		rep.Details.Add(report.NewDetailRetention(s.clock.Now(ctx), "no need to run replica retention, no origin items", ctx).WithAddTags(report.TagNoOriginItems))

		return nil
	}

	if len(st.Blueprint.Replications) == 0 {
		logMsg := "no need to run replica retention, no replications defined"
		detTag := report.TagNoDefinedReplication

		for _, originItem := range originItems {
			logAttrsCtx := report.
				NewAttrsContext().
				Obj(attrname.OriginItem, report.ObjectAttrs{Name: originItem.Name, UUID: originItem.UUID}).
				Context(ctx)

			s.Log().Trace(logAttrsCtx).Msg(logMsg)
			rep.Details.Add(report.NewDetailRetention(s.clock.Now(logAttrsCtx), logMsg, logAttrsCtx).WithAddTags(detTag))
		}

		return nil
	}

	doingParams := []storageRetentionDoingParams{}

	for j, replication := range st.Blueprint.Replications {
		logAttrsCtx := report.
			NewAttrsContext().
			Obj(attrname.Replication, report.ObjectAttrs{Name: replication.NameID.String()}).
			Obj(attrname.ReplicaStorage, report.ObjectAttrs{Name: replication.Spec.Storage.NameID.String()}).
			Context(ctx)

		switch {
		case replication.IsDisabled || replication.Spec.Retention == nil || replication.Spec.Retention.IsDisabled():
			for _, originItem := range originItems {
				logAttrsCtx2 := report.
					NewAttrsContext().
					Obj(attrname.OriginItem, report.ObjectAttrs{Name: originItem.Name, UUID: originItem.UUID}).
					Context(logAttrsCtx)

				if replication.IsDisabled {
					s.Log().Trace(logAttrsCtx2).Msg("replication '" + replication.String() + "' disabled, no need to run replica retention for origin item")
					rep.Details.Add(
						report.
							NewDetailRetention(s.clock.Now(logAttrsCtx2), "replication disabled, no need to run replica retention for origin item", logAttrsCtx2).
							WithAddTags(report.TagReplicationDisabled))

					continue
				}

				if replication.Spec.Retention == nil || replication.Spec.Retention.IsDisabled() {
					logMsg := "retention policy not defined for replication '" + replication.String() + "'"
					detTag := report.TagNoDefinedRetentionPolicy

					if replication.Spec.Retention != nil {
						logMsg = "retention disabled by policy for replication '" + replication.String() + "'"
						detTag = report.TagRetentionDisabled
					}

					s.Log().Trace(logAttrsCtx2).Msg(logMsg)
					rep.Details.Add(report.NewDetailRetention(s.clock.Now(logAttrsCtx2), logMsg, logAttrsCtx2).WithAddTags(detTag))
				}
			}

			continue
		}

		doingParams = append(
			doingParams,
			storageRetentionDoingParams{
				Context:          logAttrsCtx,
				IsReplicaStorage: true,
				Spec:             replication.Spec,
				Storage:          st.ReplicationStorage[j],
			},
		)
	}

	if len(doingParams) == 0 {
		return nil
	}

	return s.runStageRetention_do(ctx, st, rep.Details, originItems, doingParams)
}
