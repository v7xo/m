package metaname

import (
	"encoding"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

const (
	PartDelim = byte('_')

	version1 = byte(1)
)

type Name struct {
	timestamp time.Time

	originItemName       string
	originItemUUIDString string
	planName             objectid.ID
	planRunID            string
	planUUIDString       string
	timestampString      string

	originItemUUID uuidext.UUID
	planUUID       uuidext.UUID

	initialized bool
}

var (
	_ json.Marshaler           = Name{}
	_ json.Unmarshaler         = &Name{}
	_ yaml.Marshaler           = Name{}
	_ yaml.Unmarshaler         = &Name{}
	_ encoding.TextMarshaler   = Name{}
	_ encoding.TextUnmarshaler = &Name{}
)

func (v Name) PlanRunID() string {
	v.ensureInitializedPanic()

	return v.planRunID
}

func (v Name) PlanName() objectid.ID {
	v.ensureInitializedPanic()

	return v.planName
}

func (v Name) PlanUUID() uuidext.UUID {
	v.ensureInitializedPanic()

	return v.planUUID
}

func (v Name) OriginItemName() string {
	v.ensureInitializedPanic()

	return v.originItemName
}

func (v Name) OriginItemUUID() uuidext.UUID {
	v.ensureInitializedPanic()

	return v.originItemUUID
}

func (v Name) Timestamp() time.Time {
	v.ensureInitializedPanic()

	return v.timestamp
}

func (v Name) AsString() string { return v.encode() }

func (v Name) String() string {
	if !v.initialized {
		return placeholder.Uninitialized
	}

	return v.encode()
}

func (v Name) IsZero() bool {
	if !v.initialized {
		return true
	}

	return v.timestamp.IsZero() &&
		v.originItemName == "" &&
		v.originItemUUIDString == "" &&
		v.planName.IsZero() &&
		v.planRunID == "" &&
		v.planUUIDString == "" &&
		v.timestampString == "" &&
		v.originItemUUID == uuidext.Nil &&
		v.planUUID == uuidext.Nil
}

// FromString populates this snapshot meta name with value parsed from specified string (see [Parse]).
func (v *Name) FromString(val string) error {
	if v == nil {
		return nil
	}

	cp, err := Parse(val)
	if err != nil {
		return err
	}

	*v = cp

	return nil
}

//nolint:revive,mnd
func (v *Name) decode(val string) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("error occurred while decoding string; %w", err)
		}
	}()

	const valMinLen = 16 + 6 + 6
	//                ^				- trailer hex
	//                     ^		- part suffix [SnapshotMetaNamePartDelim].
	//                         ^	- assumption of any part must have 1 byte payload at least.

	if len(val) < valMinLen {
		return errs.ErrInvalidSyntax
	}

	trailerDecodedBytes, err := hex.DecodeString(val[len(val)-16:])
	if err != nil {
		return errs.Join(errs.ErrInvalidSyntax, err)
	}

	trailer := Trailer(binary.LittleEndian.Uint64(trailerDecodedBytes))
	if trailer.Version() != version1 {
		return errs.Joinf(errs.ErrInvalidSyntax, "invalid/unsupported version '%d' of name trailer", trailer.Version())
	}

	pointer := 0
	l := trailer.PartVal(PartPlanName) + 1

	if v.planName, err = objectid.Parse(val[pointer : pointer+l-1]); err != nil {
		return errs.Join(errs.ErrInvalidSyntax, err)
	}

	pointer += l
	l = trailer.PartVal(PartOriginItemName) + 1
	v.originItemName = val[pointer : pointer+l-1]

	pointer += l
	l = trailer.PartVal(PartPlanUUID) + 1
	v.planUUIDString = val[pointer : pointer+l-1]

	if v.planUUID, err = uuidext.Parse(v.planUUIDString); err != nil {
		return errs.Join(errs.ErrInvalidSyntax, err)
	}

	pointer += l
	l = trailer.PartVal(PartOriginItemUUID) + 1
	v.originItemUUIDString = val[pointer : pointer+l-1]

	if v.originItemUUID, err = uuidext.Parse(v.originItemUUIDString); err != nil {
		return errs.Join(errs.ErrInvalidSyntax, err)
	}

	pointer += l
	l = trailer.PartVal(PartTimestamp) + 1
	v.timestampString = val[pointer : pointer+l-1]

	if v.timestamp, err = time.Parse(DefaultTimestampFormat(), v.timestampString); err != nil {
		return errs.Join(errs.ErrInvalidSyntax, err)
	}

	pointer += l
	l = trailer.PartVal(PartPlanRunID) + 1
	v.planRunID = val[pointer : pointer+l-1]

	return
}

//nolint:revive,mnd
func (v Name) encode() string {
	v.ensureInitializedPanic()

	trailer := Trailer(0)
	trailer.SetVersion(version1)

	buf := make([]byte, 0, 1024)

	w := func(p Part, val string) {
		l := len(buf)

		buf = append(buf, []byte(val)...)
		buf = append(buf, PartDelim)

		trailer.SetPartVal(p, len(buf)-l-1)
	}

	w(PartPlanName, v.planName.AsString())
	w(PartOriginItemName, v.originItemName)
	w(PartPlanUUID, v.planUUIDString)
	w(PartOriginItemUUID, v.originItemUUIDString)
	w(PartTimestamp, v.timestampString)
	w(PartPlanRunID, v.planRunID)

	buf = hex.AppendEncode(buf, binary.LittleEndian.AppendUint64(nil, uint64(trailer)))

	return string(buf)
}

func (v Name) ensureInitializedPanic() {
	if !v.initialized {
		panic(fmt.Errorf("%w; type of value '%s'", errs.ErrUninitializedValue, stringsext.TypeStringForExpr(v)))
	}
}

func (v Name) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if !v.initialized {
		return errs.ErrUninitializedValue
	}

	partValidate := func(part Part, val string) {
		if len(val) == 0 {
			err = errs.Joinf(err, "required part '%s' is missing (empty)", part)

			return
		}

		valMaxLen := part.MaxLen()

		if len(val) > valMaxLen {
			err = errs.Joinf(err, "length '%d' (bytes) of part '%s' exceeds max. allowed '%d'", len(val), part, valMaxLen)
		}
	}

	partValidate(PartPlanName, v.planName.AsString())
	partValidate(PartOriginItemName, v.originItemName)
	partValidate(PartPlanUUID, v.planUUIDString)
	partValidate(PartOriginItemUUID, v.originItemUUIDString)
	partValidate(PartTimestamp, v.timestampString)
	partValidate(PartPlanRunID, v.planRunID)

	if v.timestamp.IsZero() {
		err = errs.Joinf(err, "timestamp part is zero")
	} else if !v.timestamp.Equal(v.timestamp.Truncate(time.Second)) {
		err = errs.Joinf(err, "timestamp part '%s' not precise to second", v.timestamp)
	}

	if v.originItemUUID == uuidext.Nil {
		err = errs.Joinf(err, "origin item UUID can't be a nil UUID")
	}

	if v.planUUID == uuidext.Nil {
		err = errs.Joinf(err, "plan UUID can't be a nil UUID")
	}

	return
}

func (v Name) MarshalText() ([]byte, error) {
	if !v.initialized {
		return nil, nil
	}

	return []byte(v.AsString()), nil
}

func (v *Name) UnmarshalText(text []byte) error {
	if text == nil {
		return nil
	}

	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}

	*v = parsed

	return nil
}

func (v Name) MarshalJSON() ([]byte, error) {
	if !v.initialized {
		return json.Marshal(nil)
	}

	return json.Marshal(v.AsString())
}

func (v *Name) UnmarshalJSON(b []byte) error {
	var val *string

	if err := json.Unmarshal(b, &val); err != nil {
		return err
	}

	if val == nil {
		return nil
	}

	parsed, err := Parse(*val)
	if err != nil {
		return err
	}

	*v = parsed

	return nil
}

func (v Name) MarshalYAML() (any, error) {
	if !v.initialized {
		return nil, nil
	}

	return v.AsString(), nil
}

func (v *Name) UnmarshalYAML(n *yaml.Node) error {
	var val *string

	if err := n.Decode(&val); err != nil {
		return err
	}

	if val == nil {
		return nil
	}

	parsed, err := Parse(*val)
	if err != nil {
		return err
	}

	*v = parsed

	return nil
}

func Parse(val string) (_ Name, err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("failed to parse snapshot meta name from string '%s'; %w", stringsext.TruncateDefault(val), err), errs.ErrBadArgs)
		}
	}()

	var res Name

	defer func() { err = errs.Join(err, errs.PanicErr(recover())) }()

	if err = res.decode(val); err != nil {
		return Name{}, err
	}

	res.initialized = true

	if err = res.Validate(); err != nil {
		return Name{}, err
	}

	return res, nil
}

func New(opts ...OptionFn) (_ Name, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new snapshot meta name; %w", err)
		}
	}()

	var res Name

	if err = fopt.Apply(&res, opts...); err != nil {
		return Name{}, err
	}

	res.initialized = true

	if err = res.Validate(); err != nil {
		return Name{}, err
	}

	return res, nil
}

func MustNew(opts ...OptionFn) Name {
	res, err := New(opts...)
	if err != nil {
		panic(err)
	}

	return res
}

func DefaultTimestampFormat() string {
	if testing.Testing() {
		return "20060102T15Z07:00"
	}

	return "20060102T150405Z07:00"
}
