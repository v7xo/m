package fmtr

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"hash/maphash"
	"io"
	"reflect"
	"runtime"
	"sync"

	"gopkg.in/yaml.v3"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

var (
	defaultReg = &Reg{
		m:    map[regKey]regVal{},
		mu:   &sync.RWMutex{},
		init: true,
		def:  true,
	}

	regKeyHashSeed = maphash.MakeSeed()
)

type (
	regKey struct {
		t reflect.Type
		c uint64
	}

	regVal struct{ f any }

	Reg struct {
		m    map[regKey]regVal
		mu   *sync.RWMutex
		init bool
		def  bool
	}
)

func (s *Reg) String() string {
	if s == nil {
		return placeholder.Nil
	}

	if s.def {
		return "(default, " + typestring.TypeStringForExpr(s) + ")"
	}

	return "(" + typestring.TypeStringForExpr(s) + ")"
}

func (s *Reg) Register[T any](c Code, f FormatWriter[T], opts ...OptionFn) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to register formatter in registry '%s'; %w", s.String(), err)
		}
	}()

	if err := s.ensureInitialized(); err != nil {
		return err
	}

	if f == nil {
		return errors.New("formatter not speicified (nil)")
	}

	if err := c.Validate(); err != nil {
		return err
	}

	ropts := &regOpts{}
	if err := fopt.Apply(ropts, opts...); err != nil {
		return err
	}

	k := regKey{c: maphash.String(regKeyHashSeed, string(c)), t: reflect.TypeFor[T]()}

	s.mu.Lock()

	if _, ok := s.m[k]; ok {
		switch {
		case !ropts.replace:
			s.mu.Unlock()

			return errs.ErrAlreadyExists
		}
	}

	s.m[k] = regVal{f: f}

	s.mu.Unlock()

	return nil
}

func (s *Reg) RequireExpr[T any](c Code, _ T) (_ FormatWriter[T], err error) { return s.Require[T](c) }

func (s *Reg) Require[T any](c Code) (_ FormatWriter[T], err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to find formatter in registry '%s' by specified code '%s'; %w", s.String(), c, err)
		}
	}()

	if err := s.ensureInitialized(); err != nil {
		return nil, err
	}

	if err := c.Validate(); err != nil {
		return nil, err
	}

	var (
		k   = regKey{c: maphash.String(regKeyHashSeed, string(c)), t: reflect.TypeFor[T]()}
		val regVal
		ok  bool
	)

	s.mu.RLock()

	val, ok = s.m[k]

	s.mu.RUnlock()

	if !ok {
		if d, ok := s.suggestDefault[T](c); ok {
			s.mu.Lock()

			if _, ok := s.m[k]; !ok {
				s.m[k] = regVal{f: d}
			}

			s.mu.Unlock()

			return d, nil
		}

		return nil, errs.ErrNotFound
	}

	if ft, ok := val.f.(FormatWriter[T]); ok {
		return ft, nil
	}

	return nil, errs.TypeMismatch[FormatWriter[T]](val.f)
}

func (s *Reg) MustRequire[T any](c Code) FormatWriter[T] {
	r, err := s.Require[T](c)
	if err != nil {
		panic(err)
	}

	return r
}

func (s *Reg) MustRegister[T any](c Code, f FormatWriter[T]) struct{} {
	err := s.Register[T](c, f)
	if err != nil {
		panic(err)
	}

	return struct{}{}
}

func (s *Reg) ensureInitialized() error {
	if s == nil || !s.init {
		return fmt.Errorf("%w; value type '%s'", errs.ErrNotInitializedValue, typestring.TypeStringForExpr(s))
	}

	return nil
}

func (s *Reg) suggestDefault[T any](c Code) (FormatWriterFn[T], bool) {
	if c == CodeYAML {
		return s.defYAML, true
	}

	if c == CodeJSON {
		return s.defJSON, true
	}

	if c == CodeString {
		var zero T

		if _, ok := any(zero).(interface{ String() string }); ok {
			return s.defStringer, true
		}

		return s.defStringFallback, true
	}

	return nil, false
}

func (s *Reg) defYAML[T any](_ context.Context, out io.Writer, val T, args ...any) error {
	if len(args) != 0 {
		return s.invalidArgsErr(CodeYAML, args...)
	}

	enc := yaml.NewEncoder(out)

	enc.SetIndent(2)

	return enc.Encode(val)
}

func (s *Reg) defJSON[T any](_ context.Context, out io.Writer, val T, args ...any) error {
	opts := []jsontext.Options{}

	for i, arg := range args {
		o, ok := arg.(jsontext.Options)
		if !ok {
			return fmt.Errorf("%w; invalid type '%s' of argument at '%d' position, type '%s' expected",
				s.invalidArgsErr(CodeJSON, args...),
				typestring.TypeStringOfVal(arg),
				i,
				typestring.TypeStringFor[jsontext.Options]())
		}

		opts = append(opts, o)
	}

	if len(opts) == 0 {
		opts = []jsontext.Options{jsontext.Multiline(true), jsontext.WithIndent("\t")}
	}

	enc := jsontext.NewEncoder(out, opts...)

	return json.MarshalEncode(enc, val)
}

func (s *Reg) defStringer[T any](_ context.Context, out io.Writer, val T, args ...any) error {
	if len(args) != 0 {
		return s.invalidArgsErr(CodeString, args...)
	}

	stringer := any(val).(interface{ String() string }) // nolint:forcetypeassert

	buf := []byte(stringsext.Stringer(stringer))

	n, err := out.Write(buf)
	if err != nil {
		return err
	}

	if n != len(buf) {
		return io.ErrShortWrite
	}

	return nil
}

func (s *Reg) defStringFallback[T any](_ context.Context, out io.Writer, val T, args ...any) error {
	if len(args) != 0 {
		return s.invalidArgsErr(CodeString, args...)
	}

	_, err := fmt.Fprint(out, val)

	return err
}

func (*Reg) invalidArgsErr(c Code, args ...any) error {
	formatter := placeholder.Unspecified

	if addr, _, _, ok := runtime.Caller(1); ok {
		if fn := runtime.FuncForPC(addr); fn != nil {
			formatter = fn.Name()
		}
	}

	return fmt.Errorf("specified arguments '%v' are not valid/expected for this formatter '%s' and format code '%s'", args, formatter, c)
}

func DefaultReg() *Reg { return defaultReg }

func NewReg() *Reg { return &Reg{m: map[regKey]regVal{}, mu: &sync.RWMutex{}, init: true, def: false} }

type regOpts struct {
	replace bool
}

type OptionFn func(*regOpts) error

func (o OptionFn) Replace() OptionFn { return fopt.Chain(o, func(t *regOpts) { t.replace = true }) }

func Option() OptionFn { return fopt.Nop[regOpts] }
