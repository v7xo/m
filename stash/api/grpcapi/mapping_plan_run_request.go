package grpcapi

import (
	"fmt"
	"slices"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/service/planmngr"
)

func (v *PlanRunRequest) To[
	R interface {
		planmngr.RunParams
	}]() (out R, err error) {
	if v == nil {
		return out, nil
	}

	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(out, v, err)
		}
	}()

	var resS R

	switch res := any(&resS).(type) {
	case *planmngr.RunParams:
		*res = planmngr.RunParams{
			Comment:           v.GetComment(),
			DryRun:            v.GetDryRun(),
			NotAcquireRunLock: v.GetNotAcquireLock(),
			Progress:          v.GetProgress(),
			RunID:             v.GetRunId(),
		}

		if len(v.GetEtag()) != 0 {
			if err = res.ETag.FromBytes(v.GetEtag()); err != nil {
				return out, err
			}
		}

		if err = res.Stages.FromValsNamesString(v.GetStages()); err != nil {
			return out, err
		}

		if err = res.NameID.FromString(v.GetNameId()); err != nil {
			return out, err
		}
	default:
		return out, fmt.Errorf("%w; type '%s' not supported", errs.ErrNotSupported, typestring.TypeStringForExpr(out))
	}

	return resS, nil
}

func (v *PlanRunRequest) From(in planmngr.RunParams) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	*v = PlanRunRequest{
		Comment:        in.Comment,
		DryRun:         in.DryRun,
		Etag:           slices.Clone(in.ETag),
		NameId:         in.NameID.AsString(),
		NotAcquireLock: in.NotAcquireRunLock,
		Progress:       in.Progress,
		RunId:          in.RunID,
		Stages:         in.Stages.ValsNamesString(),
	}

	return nil
}
