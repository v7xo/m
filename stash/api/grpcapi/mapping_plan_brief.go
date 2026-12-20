package grpcapi

import (
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type (
	PlanBriefList []*PlanBrief
)

func (v *PlanBrief) To[R interface{ model.PlanBrief }]() (out R, err error) {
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
	case *model.PlanBrief:
		*res = model.PlanBrief{
			IsDisabled: v.GetIsDisabled(),
		}

		if err = res.NameID.FromString(v.GetNameId()); err != nil {
			return out, err
		}

		if err = res.UUID.FromProto(v.GetUuid()); err != nil {
			return out, err
		}

		if err = res.ETag.FromBytes(v.GetEtag()); err != nil {
			return out, err
		}
	default:
		return out, fmt.Errorf("%w; type '%s' not supported", errs.ErrNotSupported, typestring.TypeStringForExpr(out))
	}

	return resS, nil
}

func (v *PlanBrief) From[
	In interface {
		model.Plan | model.PlanBrief
	}](in In) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	switch inTyped := any(in).(type) {
	case model.Plan:
		uuidPb, err := inTyped.UUID.Proto()
		if err != nil {
			return err
		}

		*v = PlanBrief{
			NameId:     inTyped.NameID.AsString(),
			IsDisabled: inTyped.IsDisabled,
			Etag:       inTyped.ETag,
			Uuid:       uuidPb,
		}
	case model.PlanBrief:
		uuidPb, err := inTyped.UUID.Proto()
		if err != nil {
			return err
		}

		*v = PlanBrief{
			NameId:     inTyped.NameID.AsString(),
			IsDisabled: inTyped.IsDisabled,
			Etag:       inTyped.ETag,
			Uuid:       uuidPb,
		}
	default:
		return fmt.Errorf("%w; type '%s' not supported", errs.ErrNotSupported, typestring.TypeStringForExpr(in))
	}

	return nil
}

func (v PlanBriefList) To[S ~[]E, E interface{ model.PlanBrief }](out *S) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(out, v, err)
		}
	}()

	if v == nil {
		if out == nil {
			return nil
		}

		*out = nil

		return nil
	}

	cp := make(S, len(v))

	for i := range len(v) {
		if cp[i], err = v[i].To[E](); err != nil {
			return err
		}
	}

	*out = cp

	return nil
}

func (v *PlanBriefList) From[S ~[]E, E interface{ model.Plan | model.PlanBrief }](in S) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	if in == nil {
		if v == nil {
			return nil
		}

		*v = nil

		return nil
	}

	cp := make(PlanBriefList, len(in))

	for i := range len(in) {
		cp[i] = &PlanBrief{}

		if err = cp[i].From(in[i]); err != nil {
			return err
		}
	}

	*v = cp

	return nil
}
