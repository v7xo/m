package enum

import (
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

var (
	cache   = map[reflect.Type]any{}
	cacheMu = &sync.RWMutex{}

	_ encoding.TextMarshaler   = Of[int8]{}
	_ encoding.TextUnmarshaler = &Of[int8]{}
	_ yaml.Marshaler           = Of[int8]{}
	_ yaml.Unmarshaler         = &Of[int8]{}
	_ json.Marshaler           = Of[int8]{}
	_ json.Unmarshaler         = &Of[int8]{}
)

type Constraint interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~int
}

type Of[T Constraint] struct {
	desc *descriptor[T]
	Val  T
}

func (v Of[T]) IsZero() bool { return v.Val == T(0) }

func (v Of[T]) HasAllFlags(f T) bool { return v.Val&f == f }

func (v Of[T]) HasAnyFlags(f T) bool { return f == 0 || v.Val&f != 0 }

func (v Of[T]) Name() string {
	if v.desc != nil {
		return v.desc.name(v.Val)
	}

	typ := reflect.TypeFor[T]()

	cacheMu.RLock()

	e, ok := cache[typ]

	cacheMu.RUnlock()

	if !ok {
		return placeholder.UnknownEnumInt(v.Val)
	}

	return e.(*descriptor[T]).name(v.Val) //nolint:forcetypeassert
}

func (v Of[T]) String() string { return placeholder.UnspecifiedIfEmpty(v.Name()) }

func (v Of[T]) MarshalYAML() (any, error) { return v.Name(), nil }

func (v *Of[T]) UnmarshalYAML(n *yaml.Node) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to unmarshal enum '%s' from YAML; %w", stringsext.TypeStringFor[T](), err)
		}
	}()

	var name string

	if err = n.Decode(&name); err != nil {
		return err
	}

	val, desc, err := parse[T](name)
	if err != nil {
		return err
	}

	*v = Of[T]{Val: val, desc: desc}

	return nil
}

func (v Of[T]) MarshalText() ([]byte, error) { return []byte(v.Name()), nil }

func (v *Of[T]) UnmarshalText(text []byte) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to unmarshal enum '%s' from '%s'; %w", stringsext.TypeStringFor[T](), stringsext.TruncateDefault(string(text)), err)
		}
	}()

	val, desc, err := parse[T](string(text))
	if err != nil {
		return err
	}

	*v = Of[T]{Val: val, desc: desc}

	return nil
}

func (v Of[T]) MarshalJSON() ([]byte, error) { return json.Marshal(v.Name()) }

func (v *Of[T]) UnmarshalJSON(b []byte) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to unmarshal enum '%s' from JSON; %w", stringsext.TypeStringFor[T](), err)
		}
	}()

	var name string

	if err = json.Unmarshal(b, &name); err != nil {
		invalidTypErr := &json.UnmarshalTypeError{}
		if !errors.As(err, &invalidTypErr) {
			return err
		}

		var val T

		if asNumErr := json.Unmarshal(b, &val); asNumErr != nil {
			return err
		}

		*v = Of[T]{Val: val}

		return nil
	}

	val, desc, parseErr := parse[T](name)
	if parseErr == nil {
		*v = Of[T]{Val: val, desc: desc}

		return nil
	}

	return parseErr
}

type ListOf[T Constraint] []Of[T]

func (v *ListOf[T]) FromValsNamesString(in string) (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(
				fmt.Errorf("failed to parse list of enum '%s' from string '%s'", typestring.TypeStringFor[T](), stringsext.TruncateDefault(in)),
				errs.ErrBadArgs)
		}
	}()

	if in == "" {
		*v = nil

		return nil
	}

	typ := reflect.TypeFor[T]()

	cacheMu.RLock()

	descAny, ok := cache[typ]

	cacheMu.RUnlock()

	if !ok {
		return errs.ErrEnumNotRegistered
	}

	desc := descAny.(*descriptor[T]) // nolint:forcetypeassert

	var cp ListOf[T]

	switch {
	case desc.flag:
		val, valErr := desc.val(in)
		if valErr != nil {
			return valErr
		}

		cp = ListOf[T]{Of[T]{Val: val, desc: desc}}
	default:
		for n := range strings.SplitSeq(in, NameDelimString) {
			val, valErr := desc.val(n)
			if valErr != nil {
				return valErr
			}

			cp = append(cp, Of[T]{Val: val, desc: desc})
		}
	}

	*v = cp

	return nil
}

func (v ListOf[T]) ValsNamesString() string {
	if len(v) == 0 {
		return ""
	}

	buf := &strings.Builder{}

	for i := range v.vals() {
		if i != 0 {
			buf.WriteByte(NameDelim)
		}

		buf.WriteString(v[i].Name())
	}

	return buf.String()
}

func (v ListOf[T]) Vals() []T {
	if v == nil {
		return nil
	}

	res := make([]T, 0, 32) // nolint

	for _, val := range v.vals() {
		res = append(res, val.Val)
	}

	return res
}

func (v ListOf[T]) vals() iter.Seq2[int, Of[T]] {
	return func(yield func(int, Of[T]) bool) {
		if len(v) == 0 {
			return
		}

		typ := reflect.TypeFor[T]()

		cacheMu.RLock()

		descAny, ok := cache[typ]

		cacheMu.RUnlock()

		if !ok {
			panic(errs.ErrEnumNotRegistered)
		}

		desc := descAny.(*descriptor[T]) // nolint:forcetypeassert
		notYet := slices.Clone(desc.valsSorted)
		br := false
		yieldC := -1

		if desc.flag {
			for _, item := range v {
				for j := 0; !br && j < len(notYet); {
					if item.Val&notYet[j] == notYet[j] {
						yieldC++

						br = !yield(yieldC, Of[T]{Val: notYet[j], desc: desc})
						notYet = slices.Delete(notYet, j, j+1)

						continue
					}

					j++
				}

				if br || len(notYet) == 0 {
					break
				}
			}

			return
		}

		for i := 0; !br && len(notYet) != 0 && i < len(v); i++ {
			if j, ok := slices.BinarySearch(notYet, v[i].Val); ok {
				yieldC++

				br = !yield(yieldC, Of[T]{Val: notYet[j], desc: desc})
				notYet = slices.Delete(notYet, j, j+1)
			}
		}
	}
}

func String[T Constraint](val T) string { return Of[T]{Val: val}.String() }

func StringSlice[E Constraint, S ~[]E](val S) string {
	return stringsext.StringerSliceConv(val, func(e E) stringsext.Iface { return Of[E]{Val: e} })
}

func Val[T Constraint](val T) Of[T] { return Of[T]{Val: val} }

func Name[T Constraint](val T) string { return Of[T]{Val: val}.Name() }

func Names[T Constraint]() stringsext.ListString {
	typ := reflect.TypeFor[T]()

	cacheMu.RLock()

	cacheVal, ok := cache[typ]

	cacheMu.RUnlock()

	if !ok {
		panic(errs.ErrEnumNotRegistered)
	}

	desc := cacheVal.(*descriptor[T]) // nolint:forcetypeassert
	res := make([]string, 0, len(desc.valsSorted))

	for i := range desc.valsSorted {
		n := desc.valToName[desc.valsSorted[i]]
		if n == "" {
			continue
		}

		res = append(res, n)
	}

	return res
}

func Parse[T Constraint](s string) (T, error) {
	val, _, err := parse[T](s)

	return val, err
}

func ParseFallback[T Constraint](val string, fallback T) (T, error) {
	res, err := Parse[T](val)
	if errors.Is(err, errs.ErrUnknownEnumInvalidFormat) {
		return fallback, nil
	}

	return res, err
}

func RegisterFlag[T Constraint](names map[T]string) error { return register[T](names, true) }

func MustRegisterFlag[T Constraint](names map[T]string) struct{} {
	if err := RegisterFlag(names); err != nil {
		panic(err)
	}

	return struct{}{}
}

func Register[T Constraint](names map[T]string) (err error) { return register[T](names, false) }

func MustRegister[T Constraint](names map[T]string) struct{} {
	if err := Register(names); err != nil {
		panic(err)
	}

	return struct{}{}
}

func register[T Constraint](names map[T]string, flag bool) (err error) {
	typ := reflect.TypeFor[T]()

	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to register enum type '%s'; %w", stringsext.TypeStringFor[T](), err)
		}
	}()

	valToName := maps.Clone(names)

	if len(valToName) == 0 {
		return fmt.Errorf("%w; enum names map is empty or nil", errs.ErrBadArgs)
	}

	cacheMu.RLock()

	_, ok := cache[typ]

	cacheMu.RUnlock()

	if ok {
		return errors.New("already registered")
	}

	nameToVal := make(map[string]T, len(valToName))
	vals := make([]T, 0, len(valToName))

	for val, name := range valToName {
		if flag && strings.IndexByte(name, NameDelim) > -1 {
			return fmt.Errorf("%w; name '%s' contain '%s', it is not allowed for flag enum", errs.ErrBadArgs, name, string(NameDelim))
		}

		if oVal, oValExists := nameToVal[name]; oValExists {
			return fmt.Errorf("%w; name '%s' is not unique, same name used for both values '%d' and '%d' at least", errs.ErrBadArgs, name, oVal, val)
		}

		nameToVal[name] = val
		vals = append(vals, val)
	}

	slices.Sort(vals)

	entry := &descriptor[T]{
		flag:       flag,
		nameToVal:  nameToVal,
		valsSorted: vals,
		valToName:  valToName,
	}

	cacheMu.Lock()

	if _, ok = cache[typ]; ok {
		cacheMu.Unlock()

		return errors.New("already registered")
	}

	cache[typ] = entry

	cacheMu.Unlock()

	return
}

func parse[T Constraint](s string) (_ T, _ *descriptor[T], err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("failed to parse '%s' as a value of enum '%s'; %w", stringsext.TruncateDefault(s), stringsext.TypeStringFor[T](), err), errs.ErrBadArgs)
		}
	}()

	typ := reflect.TypeFor[T]()

	cacheMu.RLock()

	descAny, ok := cache[typ]

	cacheMu.RUnlock()

	if !ok {
		return 0, nil, errs.ErrEnumNotRegistered
	}

	desc := descAny.(*descriptor[T]) // nolint:forcetypeassert
	val, err := desc.val(s)

	return val, desc, err
}

type descriptor[T Constraint] struct {
	valToName  map[T]string
	nameToVal  map[string]T
	valsSorted []T
	flag       bool
}

func (d *descriptor[T]) name(val T) string {
	switch {
	case !d.flag:
		n, ok := d.valToName[val]
		if ok {
			return n
		}

		return placeholder.UnknownEnumInt(val)
	}

	buf := make([]byte, 0, 128) // nolint
	c := 0

	for _, nameVal := range d.valsSorted {
		if nameVal == 0 {
			continue
		}

		if val&nameVal == nameVal {
			if c != 0 {
				buf = append(buf, NameDelim)
			}

			buf = append(buf, d.valToName[nameVal]...)

			c++
		}

		val = val & ^nameVal

		if val == 0 {
			break
		}
	}

	if val != 0 {
		if c != 0 {
			buf = append(buf, NameDelim)
		}

		buf = append(buf, placeholder.UnknownEnumInt(val)...)
	}

	return string(buf)
}

func (d *descriptor[T]) val(s string) (T, error) {
	parseName := func(n string) (T, error) {
		val, ok := d.nameToVal[n]
		if ok {
			return val, nil
		}

		return placeholder.ParseUknownEnumInt[T](n)
	}

	if !d.flag {
		return parseName(s)
	}

	var res T

	for name := range strings.SplitSeq(s, NameDelimString) {
		parsed, parseErr := parseName(name)
		if parseErr != nil {
			return 0, parseErr
		}

		res |= parsed
	}

	return res, nil
}

func ParseList[T Constraint](val string) (res ListOf[T], err error) {
	err = res.FromValsNamesString(val)

	return
}

func MustParseList[T Constraint](val string) ListOf[T] {
	res, err := ParseList[T](val)
	if err != nil {
		panic(err)
	}

	return res
}
