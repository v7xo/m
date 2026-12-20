package fmtr

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"reflect"
	"runtime"
	"slices"
	"sync"

	"gopkg.in/yaml.v3"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

var (
	defaultSet = &Set{
		m:    map[regKey]regVal{},
		mu:   &sync.RWMutex{},
		init: true,
		def:  true,
	}

	errNoFormatter = fmt.Errorf("%w; no required formatter found", errs.ErrNotFound)
)

type (
	regKey struct {
		t reflect.Type
		c Code
	}

	regVal struct{ f any }

	// Set represents formatters registry.
	Set struct {
		m                   map[regKey]regVal
		mu                  *sync.RWMutex
		defCode             Code
		defArgs             []any
		delayedInitializers []initializer
		init                bool
		def                 bool
	}
)

func (s *Set) String() string {
	if s == nil {
		return placeholder.Nil
	} else if !s.init {
		return placeholder.NotInitialized
	}

	if s.def {
		return "(default, " + typestring.TypeStringForExpr(s) + ")"
	}

	return "(" + typestring.TypeStringForExpr(s) + ")"
}

// Register registers a formatter for type T with the default format code.
//
// This method adds a formatter for the specified type T to the set using the
// set's default format code. It accepts registration options that can configure
// how the formatter is registered, such as whether to replace existing registrations
// or use built-in fallbacks.
//
// Parameters:
//   - opts: Registration options for configuring the formatter (variadic)
//
// Returns:
//   - An error if registration fails (e.g., invalid configuration, type mismatch)
//   - nil on successful registration
//
// Example usage:
//
//	err := set.Register[string](Option[string]().F(formatter))
//	if err != nil {
//	    // handle error
//	}
//
// Consider: This method uses the default format code configured for this Set instance.
// For registering with a specific format code, use RegisterForCode instead.
func (s *Set) Register[T any](opts ...RegOptFn[T]) error { return s.reg[T](nil, nil, opts...) }

func (s *Set) RegisterForCode[T any](c Code, opts ...RegOptFn[T]) error {
	return s.reg[T](nil, &c, opts...)
}

func (s *Set) Get[T any]() (FormatWriter[T], error) { return s.GetForCode[T](s.defCode) }

func (s *Set) GetForCode[T any](code Code) (ret FormatWriter[T], err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to get the formatter for type '%s' in set '%s' by specified format code '%s'; %w", typestring.TypeStringFor[T](), s.String(), code, err)

			return
		}

		if ret != nil {
			ret = &defArgsFormatWriter[T]{fmtr: ret, defArgs: s.defArgs}
		}
	}()

	if err := s.ensureInitialized(); err != nil {
		return nil, err
	}

	if err := code.Validate(); err != nil {
		return nil, err
	}

	k := regKey{c: code, t: reflect.TypeFor[T]()}

	s.mu.RLock()

	val, ok := s.m[k]

	s.mu.RUnlock()

	switch {
	case !ok:
		var builtIn FormatWriter[T]

		if builtIn, ok = s.suggestBuiltIn[T](code); ok {
			return builtIn, nil
		}

		return nil, errNoFormatter
	}

	fmtr, ok := val.f.(FormatWriter[T])
	if !ok {
		return nil, errs.TypeMismatch[FormatWriter[T]](val.f)
	}

	return fmtr, nil
}

func (s *Set) MustGet[T any](c Code) FormatWriter[T] {
	r, err := s.GetForCode[T](c)
	if err != nil {
		panic(err)
	}

	return r
}

func (s *Set) MustRegister[T any](opts ...RegOptFn[T]) struct{} {
	if err := s.Register[T](opts...); err != nil {
		panic(err)
	}

	return struct{}{}
}

func (s *Set) MustRegisterForCode[T any](c Code, opts ...RegOptFn[T]) struct{} {
	if err := s.RegisterForCode[T](c, opts...); err != nil {
		panic(err)
	}

	return struct{}{}
}

func (s *Set) reg[T any](delayedInitializers *[]initializer, codeArg *Code, opts ...RegOptFn[T]) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to register formatter for type '%s' in set '%s'; %w", typestring.TypeStringFor[T](), s.String(), err)
		}
	}()

	if err = s.ensureInitialized(); err != nil {
		return err
	}

	var code Code

	if codeArg != nil {
		if err = codeArg.Validate(); err != nil {
			return err
		}

		code = *codeArg
	} else {
		code = s.defCode
	}

	regOpts := &regOpts[T]{builtIn: true, code: code}
	if err = fopt.Apply(regOpts, opts...); err != nil {
		return err
	}

	fmtr := regOpts.fmtr

	switch fmtrTyped := fmtr.(type) {
	case initializer:
		if delayedInitializers == nil {
			if err = fmtrTyped.initialize(s); err != nil {
				return fmt.Errorf("failed to initialize specified formatter '%s'; %w", typestring.TypeStringOfVal(fmtr), err)
			}

			break
		}

		*delayedInitializers = append(*delayedInitializers, fmtrTyped)
	case nil:
		if !regOpts.builtIn {
			return errors.New("formatter not speicified (nil)")
		}

		sugg, ok := s.suggestBuiltIn[T](code)
		if !ok {
			return errors.New("no built-in formatter")
		}

		fmtr = sugg
	}

	regK := regKey{c: code, t: reflect.TypeFor[T]()}

	s.mu.Lock()

	if _, ok := s.m[regK]; ok {
		switch {
		case !regOpts.replace:
			s.mu.Unlock()

			return errs.ErrAlreadyExists
		}
	}

	s.m[regK] = regVal{f: fmtr}

	s.mu.Unlock()

	return nil
}

func (s *Set) ensureInitialized() error {
	if s == nil || !s.init {
		return fmt.Errorf("%w; value type '%s'", errs.ErrNotInitializedValue, typestring.TypeStringForExpr(s))
	}

	return nil
}

func (s *Set) suggestBuiltIn[T any](c Code) (FormatWriterFn[T], bool) {
	if c == CodeYAML {
		return s.builtInYAML, true
	}

	if c == CodeJSON {
		return s.builtInJSON, true
	}

	if c == CodeText {
		var zero T

		if _, ok := any(zero).(interface{ String() string }); ok {
			return s.builtInStringer, true
		}

		return s.builtInDefaultFormat, true
	}

	return nil, false
}

func (s *Set) builtInYAML[T any](_ context.Context, out io.Writer, val T, args ...any) error {
	if len(args) != 0 {
		return s.invalidArgsErr(CodeYAML, args...)
	}

	enc := yaml.NewEncoder(out)

	enc.SetIndent(2)

	return enc.Encode(val)
}

func (s *Set) builtInJSON[T any](_ context.Context, out io.Writer, val T, args ...any) error {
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

func (s *Set) builtInStringer[T any](_ context.Context, out io.Writer, val T, args ...any) error {
	if len(args) != 0 {
		return s.invalidArgsErr(CodeText, args...)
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

func (s *Set) builtInDefaultFormat[T any](_ context.Context, out io.Writer, val T, args ...any) error {
	if len(args) != 0 {
		return s.invalidArgsErr(CodeText, args...)
	}

	_, err := fmt.Fprint(out, val)

	return err
}

func (*Set) invalidArgsErr(c Code, args ...any) error {
	formatter := placeholder.Unspecified

	if addr, _, _, ok := runtime.Caller(1); ok {
		if fn := runtime.FuncForPC(addr); fn != nil {
			formatter = fn.Name()
		}
	}

	return fmt.Errorf("specified arguments '%v' are either not valid or not expected for this formatter '%s' and format code '%s'", args, formatter, c)
}

// Default returns the default formatter set instance.
//
// This function provides access to the globally shared default formatter set
// that is pre-configured with built-in formatters for common types and formats.
// The returned [Set] instance is initialized and ready to use for formatting operations.
//
// The default set includes built-in formatters for:
//   - YAML format (CodeYAML)
//   - JSON format (CodeJSON)
//   - String format (CodeString)
//
// Example usage:
//
//	set := Default()
//	formatter, err := set.GetForCode[string](CodeJSON)
//
// Returns a pointer to the global default Set instance which should not be modified
// as it's shared across the application.
func Default() *Set { return defaultSet }

type NewSetOptFn func(*Set) error

func (o NewSetOptFn) Register[T any](opts ...RegOptFn[T]) NewSetOptFn {
	return fopt.ChainErr(o, func(t *Set) error { return t.reg[T](&t.delayedInitializers, nil, opts...) })
}

func (o NewSetOptFn) RegisterForCode[T any](c Code, opts ...RegOptFn[T]) NewSetOptFn {
	return fopt.ChainErr(o, func(t *Set) error { return t.reg[T](&t.delayedInitializers, &c, opts...) })
}

// Make creates a new Set instance with the specified default format code and arguments.
//
// This method finalizes the configuration started by NewSet() and creates an actual
// formatter set instance. It applies all the registration options that were chained
// using Register and RegisterForCode methods, then initializes the set with the
// provided default format code and arguments.
//
// Parameters:
//   - defCode: The default format code to use for this set (required)
//   - defArgs: Optional arguments to pass to formatters by default
//
// Returns:
//   - A new *Set instance configured according to the options provided
//   - An error if the configuration is invalid or initialization fails
//
// Example usage:
//
//	set, err := NewSet().
//	    Register[string](Option[string]().F(formatter)).
//	    Make(CodeJSON)
//
// Consider: The defCode parameter must be valid (pass Validate() check), otherwise
// an error will be returned.
func (o NewSetOptFn) Make(defCode Code, defArgs ...any) (_ *Set, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[*Set](), err)
		}
	}()

	if err = defCode.Validate(); err != nil {
		return nil, fmt.Errorf("invalid default format code; %w", err)
	}

	ret := &Set{
		def:                 false,
		defArgs:             slices.Clone(defArgs),
		defCode:             defCode,
		delayedInitializers: []initializer{},
		init:                true,
		m:                   map[regKey]regVal{},
		mu:                  &sync.RWMutex{},
	}
	if err = fopt.Apply(ret, o); err != nil {
		return nil, err
	}

	for start := len(ret.delayedInitializers); start != 0; start = len(ret.delayedInitializers) {
		var lastInitErr error

		for i := 0; i < len(ret.delayedInitializers); {
			initErr := ret.delayedInitializers[i].initialize(ret)
			if initErr == nil {
				ret.delayedInitializers = ret.delayedInitializers[i+1:]

				continue
			}

			lastInitErr = initErr

			if errors.Is(initErr, errNoFormatter) {
				i++

				continue
			}

			return nil, initErr
		}

		if start == len(ret.delayedInitializers) {
			return nil, lastInitErr
		}
	}

	return ret, nil
}

// NewSet creates a new formatter set configuration function.
//
// The returned function can be used to configure and create a new Set instance
// with custom default format code and arguments. It returns a [NewSetOptFn] which
// allows chaining of registration operations via Register and [RegisterForCode] methods.
//
// Example usage:
//
//	set, err := NewSet().
//	    Register[string](Option[string]().F(formatter)).
//	    Make(CodeJSON)
//
// Returns a function that accepts configuration options for the new Set instance.
func NewSet() NewSetOptFn { return fopt.Nop[Set] }

type regOpts[T any] struct {
	fmtr    FormatWriter[T]
	code    Code
	replace bool
	builtIn bool
}

type RegOptFn[T any] func(*regOpts[T]) error

func (o RegOptFn[T]) NoBuiltInFallback() RegOptFn[T] {
	return fopt.Chain(o, func(t *regOpts[T]) { t.builtIn = false })
}

func (o RegOptFn[T]) BuiltInFallback() RegOptFn[T] {
	return fopt.Chain(o, func(t *regOpts[T]) { t.builtIn = true })
}

func (o RegOptFn[T]) F(val FormatWriter[T]) RegOptFn[T] {
	return fopt.Chain(o, func(t *regOpts[T]) { t.fmtr = val })
}

func (o RegOptFn[T]) Fn(val FormatWriterFn[T]) RegOptFn[T] {
	return fopt.Chain(o, func(t *regOpts[T]) { t.fmtr = val })
}

func (o RegOptFn[T]) Map[M any](mapper func(T) (M, error)) RegOptFn[T] {
	return fopt.Chain(
		o,
		func(t *regOpts[T]) {
			if mapper == nil {
				t.fmtr = nil

				return
			}

			t.fmtr = &mappedFormatWriter[T, M]{mapper: mapper, c: t.code}
		})
}

func (o RegOptFn[T]) Replace() RegOptFn[T] {
	return fopt.Chain(o, func(t *regOpts[T]) { t.replace = true })
}

// Option creates a new registration option for type T.
//
// This function returns a RegOptFn[T] that can be used to configure
// formatter registrations. It serves as the starting point for building
// registration options using method chaining.
//
// Example usage:
//
//	Option[string]().
//	    F(formatter).
//	    Replace()
//
// Returns an empty registration option that can be chained with other
// configuration methods like F(), Fn(), Map(), Replace(), etc.
func Option[T any]() RegOptFn[T] { return fopt.Nop[regOpts[T]] }
