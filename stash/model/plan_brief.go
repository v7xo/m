package model

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"rn.m.vo7.io/vo7io/m/gocl/misc/etag"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/api/grpcapi"
)

type PlanBrief struct {
	NameID     objectid.ID
	ETag       etag.ETag
	UUID       uuidext.UUID
	IsDisabled bool
}

func (v PlanBrief) writeString(sb *strings.Builder) {
	sb.WriteByte('(')

	sb.WriteString(v.NameID.String())

	if v.UUID != uuidext.Nil {
		sb.WriteString(", UUID: ")
		sb.WriteString(v.UUID.String())
	}

	if len(v.ETag) != 0 {
		sb.WriteString(", etag: ")
		sb.WriteString(v.ETag.String())
	}

	sb.WriteByte(')')
}

func (v PlanBrief) String() string {
	sb := &strings.Builder{}

	v.writeString(sb)

	return sb.String()
}

func (v PlanBrief) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.ETag == nil {
		return errors.New("ETag can't be nil")
	} else if len(v.ETag) == 0 {
		return errors.New("ETag can't be empty")
	}

	if v.NameID.IsZero() {
		return errors.New("name can't be empty")
	}

	if v.UUID == uuidext.Nil {
		return fmt.Errorf("invalid UUID, can't be '%s'", uuid.Nil)
	}

	return nil
}

func (v *PlanBrief) Proto() (out *grpcapi.PlanBrief, err error) {
	if v == nil {
		return nil, nil
	}

	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to map model '%s' to Protobuf model '%s'; %w", typestring.TypeStringForExpr(v), typestring.TypeStringForExpr(out), err)
		}
	}()

	res := &grpcapi.PlanBrief{
		NameId:     v.NameID.AsString(),
		IsDisabled: v.IsDisabled,
		Etag:       v.ETag,
	}

	if res.Uuid, err = v.UUID.Proto(); err != nil {
		return nil, err
	}

	return res, nil
}

func (v *PlanBrief) FromProto(in *grpcapi.PlanBrief) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	if in == nil {
		if v == nil {
			return nil
		}

		*v = PlanBrief{}

		return nil
	}

	cp := PlanBrief{
		IsDisabled: in.GetIsDisabled(),
	}

	if err = cp.NameID.FromString(in.GetNameId()); err != nil {
		return err
	}

	if err = cp.UUID.FromProto(in.GetUuid()); err != nil {
		return err
	}

	if err = cp.ETag.FromBytes(in.GetEtag()); err != nil {
		return err
	}

	*v = cp

	return nil
}

type PlanBriefList []PlanBrief

func (v PlanBriefList) SortByName() {
	slices.SortFunc(v, func(a, b PlanBrief) int { return a.NameID.CompareTo(b.NameID) })
}

func (v PlanBriefList) String() string {
	if v == nil {
		return placeholder.Nil
	} else if len(v) == 0 {
		return placeholder.Empty
	}

	sb := &strings.Builder{}

	sb.WriteByte('[')

	sb.WriteString("count: ")
	sb.WriteString(stringsext.FormatInt(len(v)))

	for i := range len(v) {
		sb.WriteString(", ")

		if i == 16 {
			sb.WriteRune(stringsext.TruncateElipsisSym)

			break
		}

		v[i].writeString(sb)
	}

	sb.WriteByte(']')

	return sb.String()
}

func (v PlanBriefList) Proto() ([]*grpcapi.PlanBrief, error) {
	if v == nil {
		return nil, nil
	}

	res := make([]*grpcapi.PlanBrief, len(v))

	for i := range len(res) {
		var err error

		if res[i], err = v[i].Proto(); err != nil {
			return nil, err
		}
	}

	return res, nil
}

func (v *PlanBriefList) FromProto(in []*grpcapi.PlanBrief) (err error) {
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
		if err = cp[i].FromProto(in[i]); err != nil {
			return err
		}
	}

	*v = cp

	return nil
}
