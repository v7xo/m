package beta

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/stash/report"
)

func (s *impl) runStagePost(ctx context.Context, st *RunState, rep *report.Stage) error {
	ctx = report.
		NewAttrsContext().
		AddReportDetailTags(report.TagClosingStorageConn).
		Context(ctx)

	for i, evltr := range st.ReplicationStorage {
		if evltr == nil {
			continue
		}

		conn, ok := evltr.TryGet()
		if !ok {
			continue
		}

		logAttrsCtx := report.
			NewAttrsContext().
			Obj(attrname.ReplicaStorage, report.ObjectAttrs{Name: st.Blueprint.Replications[i].Spec.Storage.NameID.String()}).
			Context(ctx)

		if closeErr := conn.Close(logAttrsCtx); closeErr != nil {
			s.Log().
				Err(logAttrsCtx, closeErr).
				Msgf("error while closing replication storage connection '%s' (replication '%s')", conn, st.Blueprint.Replications[i])
			rep.Details.Add(report.NewDetailCommon(s.clock.Now(logAttrsCtx), "error while closing replication storage connection", logAttrsCtx).WithErr(closeErr))

			continue
		}

		s.Log().
			Info(logAttrsCtx).
			Msgf("succeeded to close replication storage connection '%s' (replication '%s')", conn, st.Blueprint.Replications[i])
		rep.
			Details.
			Add(report.NewDetailCommon(s.clock.Now(logAttrsCtx), "succeeded to close replication storage connection", logAttrsCtx))
	}

	switch conn, ok := st.SnapshotStorage.TryGet(); ok {
	case true:
		logAttrsCtx := report.
			NewAttrsContext().
			Obj(attrname.SnapshotStorage, report.ObjectAttrs{Name: st.Blueprint.Snapshot.Storage.NameID.String()}).
			Context(ctx)

		if closeErr := conn.Close(logAttrsCtx); closeErr != nil {
			s.Log().
				Err(logAttrsCtx, closeErr).
				Msgf("error while closing snapshot storage connection '%s'", conn)
			rep.Details.Add(report.NewDetailCommon(s.clock.Now(logAttrsCtx), "error while closing snapshot storage connection", logAttrsCtx).WithErr(closeErr))

			break
		}

		s.Log().
			Info(logAttrsCtx).
			Msgf("succeeded to close snapshot storage connection '%s'", conn)
		rep.Details.Add(report.NewDetailCommon(s.clock.Now(logAttrsCtx), "succeeded to close snapshot storage connection", logAttrsCtx))
	}

	switch conn, ok := st.OriginStorage.TryGet(); ok {
	case true:
		logAttrsCtx := report.
			NewAttrsContext().
			Obj(attrname.OriginStorage, report.ObjectAttrs{Name: st.Blueprint.Origin.NameID.String()}).
			Context(ctx)

		if closeErr := conn.Close(logAttrsCtx); closeErr != nil {
			s.Log().
				Err(logAttrsCtx, closeErr).
				Msgf("error while closing origin storage connection '%s'", conn)
			rep.Details.Add(report.NewDetailCommon(s.clock.Now(logAttrsCtx), "error while closing origin storage connection", logAttrsCtx).WithErr(closeErr))

			break
		}

		s.Log().
			Info(logAttrsCtx).
			Msgf("succeeded to close origin storage connection '%s'", conn)
		rep.Details.Add(report.NewDetailCommon(s.clock.Now(logAttrsCtx), "succeeded to close origin storage connection", logAttrsCtx))
	}

	return nil
}
