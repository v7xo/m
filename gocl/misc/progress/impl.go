package progress

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"rn.m.vo7.io/vo7io/m/gocl/misc/contextext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
)

type (
	Progress[T any] interface {
		// Report pushes progress change value.
		//
		// Any implementation must be non blocking.
		Report(val T)
	}

	of[T any] struct {
		_ noCopy

		receiver         func(T)
		stopDelivery     context.Context
		stopSig          context.CancelFunc
		mu               *sync.Mutex
		awakeDeliverySig *atomic.Pointer[chan struct{}]
		deliveryDone     *atomic.Pointer[chan struct{}]
		buf              []T
		readPos          int
		writePos         int
		cap              int
		readAvail        int
	}

	noCopy struct{}
)

var _ Progress[struct{}] = &of[struct{}]{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

func (s *of[T]) StopDelivery(wait bool) {
	s.stopSig()

	if !wait {
		return
	}

	var waitOn, newWaitOn chan struct{}

	for {
		curr := s.deliveryDone.Load()
		if curr != nil {
			waitOn = *curr

			if newWaitOn != nil {
				close(newWaitOn)
			}

			break
		}

		if newWaitOn == nil {
			newWaitOn = make(chan struct{})
		}

		if s.deliveryDone.CompareAndSwap(curr, &newWaitOn) {
			waitOn = newWaitOn

			break
		}
	}

	<-waitOn
}

func (s *of[T]) Report(val T) {
	s.mu.Lock()

	if s.buf == nil {
		s.mu.Unlock()

		return
	}

	s.buf[s.writePos] = val
	s.writePos = (s.writePos + 1) % s.cap

	if s.readAvail == s.cap {
		s.readPos = (s.readPos + 1) % s.cap
	} else {
		s.readAvail++
	}

	s.mu.Unlock()

	if awake := s.awakeDeliverySig.Swap(nil); awake != nil {
		close(*awake)
	}
}

func (s *of[T]) consume() (T, bool) {
	var val, zero T

	s.mu.Lock()

	if s.buf == nil {
		s.mu.Unlock()

		return zero, false
	}

	if s.readAvail == 0 {
		s.mu.Unlock()

		return zero, false
	}

	s.readAvail--
	val = s.buf[s.readPos]
	s.buf[s.readPos] = zero
	s.readPos = (s.readPos + 1) % s.cap

	s.mu.Unlock()

	return val, true
}

func (s *of[T]) doDelivery() {
	defer func() {
		newDeliveryDone := make(chan struct{})

		for {
			curr := s.deliveryDone.Load()
			if curr != nil {
				close(newDeliveryDone)
				close(*curr)

				return
			}

			if s.deliveryDone.CompareAndSwap(curr, &newDeliveryDone) {
				close(newDeliveryDone)

				return
			}
		}
	}()

	awake := make(chan struct{})
	stopFn := func() {
		if awakePtr := s.awakeDeliverySig.Swap(nil); awakePtr != nil {
			close(*awakePtr)
		}

		s.mu.Lock()

		s.buf = nil

		s.mu.Unlock()
	}

	s.awakeDeliverySig.Store(&awake)

	for {
		select {
		case <-s.stopDelivery.Done():
			stopFn()

			return
		default:
		}

		select {
		case <-awake:
			awake = make(chan struct{})

			s.awakeDeliverySig.Store(&awake)

			for {
				val, ok := s.consume()
				if ok {
					s.receiver(val)

					select {
					case <-s.stopDelivery.Done():
						stopFn()

						return
					default:
					}

					continue
				}

				break
			}
		case <-s.stopDelivery.Done():
			stopFn()

			return
		}
	}
}

func New[T any](opts ...OptionFn[T]) (_ *of[T], err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[of[T]](), err)
		}
	}()

	res := &of[T]{
		awakeDeliverySig: &atomic.Pointer[chan struct{}]{},
		cap:              DefaultCapacity,
		mu:               &sync.Mutex{},
		deliveryDone:     &atomic.Pointer[chan struct{}]{},
	}
	if err = fopt.Apply(res, opts...); err != nil {
		return nil, err
	}

	if res.cap < 1 {
		return nil, errors.New("buffer capacity can't be less than one")
	}

	if res.receiver == nil {
		return nil, errors.New("no receiver function specified (nil)")
	}

	if res.stopDelivery == nil {
		res.stopDelivery, res.stopSig = context.WithCancel(contextext.AppGracefulEnd(nil))
	} else {
		res.stopDelivery, res.stopSig = context.WithCancel(res.stopDelivery)
	}

	res.buf = make([]T, res.cap)

	go res.doDelivery()

	return res, nil
}
