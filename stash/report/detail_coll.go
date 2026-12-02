package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"sync"
	"sync/atomic"
	"unsafe"

	"gopkg.in/yaml.v3"

	"rn.m.vo7.io/vo7io/m/gocl/misc/progress"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
)

type (
	noCopy struct{}

	DetailColl struct {
		_ noCopy

		prog         progress.Progress[Detail]
		statePointer unsafe.Pointer
		items        []Detail
	}

	detailCollState struct {
		coll *DetailColl
		mu   *sync.RWMutex
		prog progress.Progress[Detail]
	}
)

var (
	_ yaml.Marshaler   = &DetailColl{}
	_ yaml.Unmarshaler = &DetailColl{}
	_ json.Marshaler   = &DetailColl{}
	_ json.Unmarshaler = &DetailColl{}
)

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

func (v *DetailColl) IsZero() bool { return v == nil || len(v.items) == 0 }

func (v *DetailColl) MarshalYAML() (any, error) {
	if v == nil {
		return nil, nil
	}

	return v.poly(), nil
}

func (v *DetailColl) UnmarshalYAML(n *yaml.Node) error {
	var itemsPoly []poly.Of[Detail]

	if err := n.Decode(&itemsPoly); err != nil {
		return err
	}

	var items []Detail

	for i := range len(itemsPoly) {
		items = append(items, itemsPoly[i].Val)
	}

	*v = DetailColl{items: items}

	return nil
}

func (v *DetailColl) MarshalJSON() ([]byte, error) {
	var items []poly.Of[Detail]

	if v != nil {
		items = v.poly()
	}

	return json.Marshal(items)
}

func (v *DetailColl) UnmarshalJSON(b []byte) error {
	var itemsPoly []poly.Of[Detail]

	if err := json.Unmarshal(b, &itemsPoly); err != nil {
		return err
	}

	var items []Detail

	for i := range len(itemsPoly) {
		items = append(items, itemsPoly[i].Val)
	}

	*v = DetailColl{items: items}

	return nil
}

func (v *DetailColl) Add(d Detail) {
	st := v.state(true)

	st.mu.Lock()

	v.items = append(v.items, d)

	st.mu.Unlock()

	if st.prog != nil {
		st.prog.Report(d)
	}
}

func (v *DetailColl) Count() (res int) {
	state := v.state(false)

	state.mu.RLock()

	res = len(v.items)

	state.mu.RUnlock()

	return
}

func (v *DetailColl) HasAnyTag(tags Tag) bool {
	for _, d := range v.Items() {
		if d.Tags().HasAny(tags) {
			return true
		}
	}

	return false
}

func (v *DetailColl) Items() iter.Seq2[int, Detail] {
	return func(yield func(int, Detail) bool) {
		state := v.state(false)

		state.mu.RLock()

		items := v.items

		for i := range items {
			if !yield(i, items[i]) {
				break
			}
		}

		state.mu.RUnlock()
	}
}

func (v *DetailColl) ItemsOf[T Detail](predic func(y T) bool) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		state := v.state(false)

		state.mu.RLock()

		c := -1
		items := v.items

		for _, item := range items {
			typed, ok := item.(T)
			if !ok {
				continue
			}

			if predic != nil && !predic(typed) {
				continue
			}

			c++

			if !yield(c, typed) {
				break
			}
		}

		state.mu.RUnlock()
	}
}

func (v *DetailColl) poly() []poly.Of[Detail] {
	res := make([]poly.Of[Detail], 0, v.Count())

	for _, d := range v.Items() {
		res = append(res, poly.Val(d))
	}

	if len(res) == 0 {
		return nil
	}

	return res
}

func (v *DetailColl) ensureNotNil() {
	if v == nil {
		panic(fmt.Errorf("%w; type '%s'", errs.ErrNilValue, typestring.TypeStringForExpr(v)))
	}
}

func (v *DetailColl) state(checkOwn bool) *detailCollState {
	v.ensureNotNil()

	for {
		currSt := (*detailCollState)(atomic.LoadPointer(&v.statePointer))
		if currSt == nil {
			newSt := &detailCollState{
				coll: v,
				mu:   &sync.RWMutex{},
				prog: v.prog,
			}

			if atomic.CompareAndSwapPointer(&v.statePointer, unsafe.Pointer(currSt), unsafe.Pointer(newSt)) {
				return newSt
			}

			continue
		}

		if checkOwn && currSt.coll != v {
			panic(errors.New("illegal use of report details collection (type '" + typestring.TypeStringForExpr(v) + "') copied by value"))
		}

		return currSt
	}
}

func NewDetailColl(prog progress.Progress[Detail]) *DetailColl { return &DetailColl{prog: prog} }
