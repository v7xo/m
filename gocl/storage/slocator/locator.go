package slocator

import (
	"errors"
	"fmt"
	"iter"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/ptrof"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
)

// nolint:tagalign
type Locator struct {
	NameID      objectid.ID     `yaml:"name_id" json:"name_id"`
	Description string          `yaml:"description,omitempty" json:"description,omitempty"`
	Target      poly.Of[Target] `yaml:"target" json:"target"`
	Backend     LocatorList     `yaml:"backend,omitempty" json:"backend,omitempty"`
}

func (v *Locator) AllCount() int {
	var c int

	for range v.All() {
		c++
	}

	return c
}

func (v *Locator) All() iter.Seq2[int, Locator] {
	return func(yield func(int, Locator) bool) {
		if v == nil {
			return
		}

		var (
			buf = []Locator{*v}
			c   = -1
			loc Locator
		)

		for len(buf) != 0 {
			loc = buf[0]
			buf = buf[1:]
			c++

			if !yield(c, loc) {
				return
			}

			buf = append(buf, loc.Backend...)
		}
	}
}

func (v *Locator) VisitEval[T any](fn func(i int, l *Locator, backends []T) (T, error)) (T, error) {
	var zero T

	if v == nil {
		return zero, nil
	}

	type e struct {
		p   *e       // parent locator
		l   *Locator // locator itself.
		b   []T      // evaluated backends.
		pbi int      // index in parent's backends slice.
		ceb int      // count of evaluated backends.
	}

	coll := []*e{{l: v, b: make([]T, len(v.Backend))}}
	c := -1

	for {
		curr := coll[len(coll)-1]

		if curr.ceb == len(curr.b) {
			c++

			if curr.p == nil {
				return fn(c, curr.l, curr.b)
			}

			backend, err := fn(c, curr.l, curr.b)
			if err != nil {
				return zero, err
			}

			curr.p.b[curr.pbi] = backend
			curr.p.ceb++

			coll = coll[:len(coll)-1]

			continue
		}

		for j := range len(curr.l.Backend) {
			coll = append(coll, &e{p: curr, pbi: j, l: &curr.l.Backend[j], b: make([]T, len(curr.l.Backend[j].Backend))})
		}
	}
}

func (v Locator) String() string {
	sb := strings.Builder{}
	w := func(n, v string) {
		if sb.Len() > 1 {
			sb.WriteString(", ")
		}

		sb.WriteString(n)
		sb.WriteString(": ")
		sb.WriteString(v)
	}

	sb.WriteByte('(')

	w("name ID", v.NameID.String())
	w("target", v.Target.String())
	w("backends count", stringsext.FormatInt(len(v.Backend)))

	sb.WriteByte(')')

	return sb.String()
}

func (v Locator) Validate() error { return v.validate(0) }

func (v Locator) validate(depth int) (err error) {
	if depth == 0 {
		defer func() {
			if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
				err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
			}
		}()
	}

	if v.NameID.IsZero() {
		return errors.New("no name ID specified")
	}

	if ptrof.IsNil(v.Target.Val) {
		return errors.New("no target specified (nil)")
	}

	if err = v.Target.Val.Validate(); err != nil {
		return fmt.Errorf("target not valid; %w", err)
	}

	backendName := map[objectid.ID]int{}

	for i := range len(v.Backend) {
		if err = v.Backend[i].validate(depth + 1); err != nil {
			if depth == 0 {
				return fmt.Errorf("backend locator at '%d' position not valid; %w", i, err)
			}

			return fmt.Errorf("backend locator at '%d' position ('%d' depth) not valid; %w", i, depth, err)
		}

		if pos, ok := backendName[v.Backend[i].NameID]; ok {
			return fmt.Errorf("name ID '%s' of backend locator at '%d' position is not unique, same name ID assigned to backend locator at '%d' position;",
				v.Backend[i].NameID,
				i,
				pos)
		}

		backendName[v.Backend[i].NameID] = i
	}

	return
}

type LocatorList []Locator

func (v LocatorList) String() string {
	if v == nil {
		return placeholder.Nil
	} else if len(v) == 0 {
		return placeholder.Empty
	}

	sb := strings.Builder{}

	sb.WriteByte('[')

	sb.WriteString("count: ")
	sb.WriteString(stringsext.FormatInt(len(v)))

	for i := range len(v) {
		sb.WriteString(", ")

		if i == 32 {
			sb.WriteRune(stringsext.TruncateElipsisSym)

			break
		}

		sb.WriteString(v[i].String())
	}

	sb.WriteByte(']')

	return sb.String()
}
