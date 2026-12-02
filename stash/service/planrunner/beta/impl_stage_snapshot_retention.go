package beta

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/stash/report"
)

func (s *impl) runStageSnapshotRetention(ctx context.Context, st *RunState, rep *report.Stage) error {
	ctx, originItems, err := s.discoverOriginItems(ctx, st)
	if err != nil {
		return err
	}

	if len(originItems) == 0 {
		s.Log().Warn(ctx).Msg("no need to run snapshot retention, no origin items")
		rep.Details.Add(report.NewDetailRetention(s.clock.Now(ctx), "no need to run snapshot retention, no origin items", ctx).WithAddTags(report.TagNoOriginItems))

		return nil
	}

	ctx = report.
		NewAttrsContext().
		Obj(attrname.SnapshotStorage, report.ObjectAttrs{Name: st.Blueprint.Snapshot.Storage.NameID.String()}).
		Context(ctx)

	if st.Blueprint.Snapshot.Retention == nil || st.Blueprint.Snapshot.Retention.IsDisabled() {
		logMsg := "retention policy not defined"
		detTag := report.TagNoDefinedRetentionPolicy

		if st.Blueprint.Snapshot.Retention != nil {
			logMsg = "retention disabled by policy"
			detTag = report.TagRetentionDisabled
		}

		for _, originItem := range originItems {
			logAttrsCtx := report.
				NewAttrsContext().
				Obj(attrname.OriginItem, report.ObjectAttrs{Name: originItem.Name, UUID: originItem.UUID}).
				Context(ctx)

			s.Log().Trace(logAttrsCtx).Msg(logMsg)
			rep.Details.Add(report.NewDetailRetention(s.clock.Now(ctx), logMsg, logAttrsCtx).WithAddTags(detTag))
		}

		return nil
	}

	doingParams := []storageRetentionDoingParams{
		{
			Context:          ctx,
			IsReplicaStorage: false,
			Spec:             st.Blueprint.Snapshot,
			Storage:          st.SnapshotStorage,
		},
	}

	return s.runStageRetention_do(ctx, st, rep.Details, originItems, doingParams)
}
