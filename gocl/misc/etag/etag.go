package etag

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"

	"gopkg.in/yaml.v3"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type ETag []byte

const ETagMaxLen = 32

var (
	_ yaml.Marshaler   = ETag{}
	_ yaml.Unmarshaler = &ETag{}
	_ json.Marshaler   = ETag{}
	_ json.Unmarshaler = &ETag{}
)

func (v ETag) IsZero() bool { return len(v) == 0 }

func (v ETag) Equal(to ETag) bool { return slices.Equal(v, to) }

func (v ETag) MarshalJSON() ([]byte, error) {
	if v == nil {
		return json.Marshal(nil)
	}

	if len(v) == 0 {
		return json.Marshal(nil)
	}

	return json.Marshal(base64.StdEncoding.EncodeToString(v))
}

func (v *ETag) UnmarshalJSON(b []byte) error {
	var base64Str *string

	if err := json.Unmarshal(b, &base64Str); err != nil {
		return err
	}

	if base64Str == nil {
		*v = nil

		return nil
	} else if *base64Str == "" {
		*v = ETag{}

		return nil
	}

	base64Decoded, err := base64.StdEncoding.DecodeString(*base64Str)
	if err != nil {
		return err
	}

	*v = ETag(base64Decoded)

	return nil
}

func (v ETag) MarshalYAML() (any, error) {
	if v == nil {
		return nil, nil
	}

	if len(v) == 0 {
		return "", nil
	}

	return base64.StdEncoding.EncodeToString(v), nil
}

func (v *ETag) UnmarshalYAML(val *yaml.Node) error {
	if val == nil {
		*v = nil

		return nil
	}

	var base64String string

	if err := val.Decode(&base64String); err != nil {
		return err
	} else if base64String == "" {
		*v = ETag{}

		return nil
	}

	base64Decoded, err := base64.StdEncoding.DecodeString(base64String)
	if err != nil {
		return err
	}

	*v = ETag(base64Decoded)

	return nil
}

func (v ETag) String() string {
	if v == nil {
		return placeholder.Nil
	}

	if len(v) == 0 {
		return placeholder.Empty
	}

	return base64.StdEncoding.EncodeToString(v)
}

func (v *ETag) FromBytes(in []byte) (err error) {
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

	if len(in) > ETagMaxLen {
		return fmt.Errorf("length '%d' too big, max. '%d' expected", len(in), ETagMaxLen)
	}

	*v = ETag(slices.Clone(in))

	return nil
}

func (v *ETag) FromBase64(in string) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	if in == "" {
		if v == nil {
			return nil
		}

		*v = nil

		return nil
	}

	dec, err := base64.StdEncoding.DecodeString(in)
	if err != nil {
		return err
	}

	if len(dec) > ETagMaxLen {
		return fmt.Errorf("length '%d' too big, max. '%d' expected", len(dec), ETagMaxLen)
	}

	*v = ETag(dec)

	return nil
}

func ParseETagBase64(val string) (ETag, error) {
	var res ETag

	if err := res.FromBase64(val); err != nil {
		return nil, err
	}

	return res, nil
}

func MustParseETagBase64(val string) ETag {
	res, err := ParseETagBase64(val)
	if err != nil {
		panic(err)
	}

	return res
}
