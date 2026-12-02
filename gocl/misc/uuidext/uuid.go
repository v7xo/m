package uuidext

import (
	"bytes"
	"encoding"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	pbt "rn.m.vo7.io/vo7io/m/gocl/pbt/types"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type UUID uuid.UUID

var (
	Nil = UUID(uuid.Nil)

	_ encoding.TextMarshaler     = UUID{}
	_ encoding.TextUnmarshaler   = &UUID{}
	_ encoding.BinaryMarshaler   = UUID{}
	_ encoding.BinaryUnmarshaler = &UUID{}
)

func (v *UUID) FromProto(in *pbt.UUIDV1) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	if in == nil {
		if v != nil {
			*v = UUID(uuid.Nil)
		}

		return nil
	}

	switch oneof := in.GetValOneof().(type) {
	case *pbt.UUIDV1_Bin:
		cp, parseErr := uuid.ParseBytes(oneof.Bin)
		if parseErr != nil {
			return parseErr
		}

		*v = UUID(cp)
	case *pbt.UUIDV1_Hex:
		cp, parseErr := uuid.Parse(oneof.Hex)
		if parseErr != nil {
			return parseErr
		}

		*v = UUID(cp)
	default:
		return fmt.Errorf("%w; type of value '%s'", errs.ErrProtoUnknownOneofCase, typestring.TypeStringOfVal(in.GetValOneof()))
	}

	return nil
}

func (v *UUID) Proto() (*pbt.UUIDV1, error) {
	if v == nil {
		return nil, nil
	}

	return &pbt.UUIDV1{ValOneof: &pbt.UUIDV1_Bin{Bin: (*v)[:]}}, nil
}

func (v UUID) AsGoog() uuid.UUID { return uuid.UUID(v) }

func (v UUID) String() string { return uuid.UUID(v).String() }

// MarshalText implements [encoding.TextMarshaler].
func (v UUID) MarshalText() ([]byte, error) { return v.AsGoog().MarshalText() }

// UnmarshalText implements [encoding.TextUnmarshaler].
func (v *UUID) UnmarshalText(data []byte) error {
	var g uuid.UUID

	if err := g.UnmarshalText(data); err != nil {
		return err
	}

	*v = UUID(g)

	return nil
}

// MarshalBinary implements [encoding.BinaryMarshaler].
func (v UUID) MarshalBinary() ([]byte, error) { return v.AsGoog().MarshalBinary() }

// UnmarshalBinary implements [encoding.BinaryUnmarshaler].
func (v *UUID) UnmarshalBinary(data []byte) error {
	var g uuid.UUID

	if err := g.UnmarshalBinary(data); err != nil {
		return err
	}

	*v = UUID(g)

	return nil
}

func Parse(s string) (UUID, error) {
	p, err := uuid.Parse(s)

	return UUID(p), err
}

func MustParse(s string) UUID { return UUID(uuid.MustParse(s)) }

type List []UUID

func (v *List) FromProto(in []*pbt.UUIDV1) (err error) {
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

	cp := make(List, len(in))

	for i := range len(in) {
		if err := cp[i].FromProto(in[i]); err != nil {
			return err
		}
	}

	*v = cp

	return nil
}

func (v List) Proto() ([]*pbt.UUIDV1, error) {
	if v == nil {
		return nil, nil
	}

	res := make([]*pbt.UUIDV1, len(v))
	for i := range len(res) {
		var err error

		if res[i], err = v[i].Proto(); err != nil {
			return nil, err
		}
	}

	return res, nil
}

func (v List) Uniq() map[UUID]struct{} {
	if v == nil {
		return nil
	}

	ret := make(map[UUID]struct{}, len(v))

	for i := range len(v) {
		ret[v[i]] = struct{}{}
	}

	return ret
}

func (v List) String() string {
	if v == nil {
		return placeholder.Nil
	}

	sb := &strings.Builder{}

	sb.WriteByte('[')

	sb.WriteString("count: ")
	sb.WriteString(strconv.Itoa(len(v)))

	const maxCount = 32

	for i := range len(v) {
		sb.WriteString(", ")

		if i < maxCount {
			sb.WriteString(v[i].String())

			continue
		}

		sb.WriteRune(stringsext.TruncateElipsisSym)

		break
	}

	sb.WriteByte(']')

	return sb.String()
}

func (v *List) FromString[S ~[]E, E ~string](val S) (err error) {
	if v == nil {
		return nil
	}

	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to parse '%s' from '%s'; %w", typestring.TypeStringForExpr(v), typestring.TypeStringForExpr(val), err)
		}
	}()

	if val == nil {
		*v = nil

		return nil
	}

	cp := make(List, len(val))

	for i := range len(val) {
		val, err := uuid.Parse(string(val[i]))
		if err != nil {
			return fmt.Errorf("failed to parse item '%s' at '%d' position; %w", stringsext.TruncateDefault(string(val[i])), i, err)
		}

		cp[i] = UUID(val)
	}

	*v = cp

	return nil
}

func (v List) Sort(desc bool) {
	if desc {
		slices.SortFunc(v, func(a, b UUID) int { return bytes.Compare(b[:], a[:]) })

		return
	}

	slices.SortFunc(v, func(a, b UUID) int { return bytes.Compare(a[:], b[:]) })
}

func (v List) BinarySearch(val UUID, desc bool) (int, bool) {
	if desc {
		return slices.BinarySearchFunc(v, val, func(a, b UUID) int { return bytes.Compare(b[:], a[:]) })
	}

	return slices.BinarySearchFunc(v, val, func(a, b UUID) int { return bytes.Compare(a[:], b[:]) })
}
