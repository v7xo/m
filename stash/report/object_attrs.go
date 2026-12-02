package report

import (
	"context"
	"encoding/json"
	"strings"

	"gopkg.in/yaml.v3"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
)

// nolint:tagalign
type (
	ObjectAttrs struct {
		Name string
		UUID uuidext.UUID
	}

	objectAttrsSerde struct {
		Name *string       `yaml:"name,omitempty" json:"name,omitempty"`
		UUID *uuidext.UUID `yaml:"uuid,omitempty" json:"uuid,omitempty"`
	}
)

var (
	_ json.Marshaler   = ObjectAttrs{}
	_ json.Unmarshaler = &ObjectAttrs{}
	_ yaml.Marshaler   = ObjectAttrs{}
	_ yaml.Unmarshaler = &ObjectAttrs{}
)

func (v ObjectAttrs) serde() (res objectAttrsSerde) {
	if len(v.Name) != 0 {
		res.Name = &v.Name
	}

	if v.UUID != uuidext.Nil {
		res.UUID = &v.UUID
	}

	return
}

func (v *ObjectAttrs) fromSerde(serde objectAttrsSerde) {
	if v == nil {
		return
	}

	cp := ObjectAttrs{}

	if serde.Name != nil {
		cp.Name = *serde.Name
	}

	if serde.UUID != nil {
		cp.UUID = *serde.UUID
	}

	*v = cp

	return
}

func (v ObjectAttrs) MarshalJSON() ([]byte, error) { return json.Marshal(v.serde()) }
func (v ObjectAttrs) MarshalYAML() (any, error)    { return v.serde(), nil }

func (v *ObjectAttrs) UnmarshalJSON(b []byte) error {
	var serde objectAttrsSerde

	if err := json.Unmarshal(b, &serde); err != nil {
		return err
	}

	v.fromSerde(serde)

	return nil
}

func (v *ObjectAttrs) UnmarshalYAML(n *yaml.Node) error {
	var serde objectAttrsSerde

	if err := n.Decode(&serde); err != nil {
		return err
	}

	v.fromSerde(serde)

	return nil
}

func (v ObjectAttrs) IsZero() bool { return v.Name == "" && v.UUID == uuidext.Nil }

func (v ObjectAttrs) String() string {
	if v.IsZero() {
		return "()"
	}

	sb := strings.Builder{}

	sb.WriteByte('(')

	if v.Name != "" {
		sb.WriteString(v.Name)
	}

	if v.UUID != uuidext.Nil {
		if sb.Len() > 1 {
			sb.WriteString(", ")
		}

		sb.WriteString(v.UUID.String())
	}

	sb.WriteByte(')')

	return sb.String()
}

func (dst *ObjectAttrs) FromContext(ctx context.Context, n attrname.Name) (bool, error) {
	if dst == nil {
		return false, nil
	}

	dict, ok, err := attrname.DictFromContext(ctx)
	if err != nil || !ok {
		return false, err
	}

	val, ok := dict[n]
	if !ok {
		return false, nil
	}

	switch valTyped := val.(type) {
	case nil:
		*dst = ObjectAttrs{}
	case *ObjectAttrs:
		if valTyped == nil {
			*dst = ObjectAttrs{}
		} else {
			*dst = *valTyped
		}
	case ObjectAttrs:
		*dst = valTyped
	default:
		return false, nil
	}

	return true, nil
}
