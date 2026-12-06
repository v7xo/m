package netipext

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"math"
	"math/bits"
	"net/netip"
	"slices"
	"sync"

	"rn.m.vo7.io/vo7io/m/gocl/fmtr"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type IP4Block struct {
	start uint32
	end   uint32
}

func (dst *IP4Block) FromUint32(start, end uint32) error {
	if dst == nil {
		return nil
	}

	if start > end {
		return fmt.Errorf("failed to map '%s' from uint32 range '[%d; %d]'; start can't be greater than end", stringsext.TypeStringFor[IP4Block](), start, end)
	}

	*dst = IP4Block{start: start, end: end}

	return nil
}

func (v IP4Block) Start() netip.Addr {
	return netip.AddrFrom4([4]byte{byte(v.start >> 24), byte(v.start >> 16), byte(v.start >> 8), byte(v.start)}) // nolint:mnd,revive
}

func (v IP4Block) End() netip.Addr {
	return netip.AddrFrom4([4]byte{byte(v.end >> 24), byte(v.end >> 16), byte(v.end >> 8), byte(v.end)}) // nolint:mnd,revive
}

func (v IP4Block) String() string {
	return "(" + v.Start().String() + " - " + v.End().String() + ")"
}

func (v IP4Block) ToPrefixes() []netip.Prefix {
	res := make([]netip.Prefix, 0, 1024)
	blockStart, blockEnd := v.start, v.end

	for blockStart <= blockEnd {
		blockSize := uint64(blockEnd-blockStart) + 1
		blockSizeBits := uint32(bits.Len64(blockSize) - 1)
		freeBits := uint32(bits.TrailingZeros32(blockStart))

		shift := min(blockSizeBits, freeBits)
		cidr := int(32 - shift)
		ip := netip.AddrFrom4([4]byte{byte(blockStart >> 24), byte(blockStart >> 16), byte(blockStart >> 8), byte(blockStart)}) // nolint:mnd,revive

		res = append(res, netip.PrefixFrom(ip, cidr))

		usedBlockSize := uint64(1) << shift

		if uint64(math.MaxUint32-blockStart) < usedBlockSize {
			break
		}

		blockStart += uint32(usedBlockSize)
	}

	return res
}

var (
	_ = fmtr.Default().MustRegisterForCode(fmtr.CodeLinuxAddIPRoute, fmtr.Option[IP4BlockList]().F((&IP4BlockList{}).formatter(fmtr.CodeLinuxAddIPRoute)))
	_ = fmtr.Default().MustRegisterForCode(fmtr.CodeWGAllowedIP, fmtr.Option[IP4BlockList]().F((&IP4BlockList{}).formatter(fmtr.CodeWGAllowedIP)))
	_ = fmtr.Default().MustRegisterForCode(fmtr.CodeWGConfAllowedIP, fmtr.Option[IP4BlockList]().F((&IP4BlockList{}).formatter(fmtr.CodeWGConfAllowedIP)))
)

type IP4BlockList []IP4Block

//nolint:gocognit
func (*IP4BlockList) formatter(c fmtr.Code) fmtr.FormatWriterFn[IP4BlockList] {
	return func(ctx context.Context, out io.Writer, val IP4BlockList, args ...any) error {
		invalidArgsErr := fmt.Errorf("specified arguments '%v' not valid for this formatter '%s' and format code '%s'",
			args,
			typestring.TypeStringFor[fmtr.FormatWriterFn[IP4BlockList]](),
			c)

		if len(val) == 0 {
			return nil
		}

		var (
			sep []byte
			wFn func(val string) error
		)

		if c == fmtr.CodeWGAllowedIP {
			if len(args) != 0 {
				return invalidArgsErr
			}

			sep = []byte{','}
			wFn = func(val string) error {
				_, writeErr := out.Write([]byte(val))

				return writeErr
			}
		} else if c == fmtr.CodeWGConfAllowedIP {
			if len(args) != 0 {
				return invalidArgsErr
			}

			sep = []byte{'\n'}
			wFn = func(val string) error {
				_, writeErr := out.Write([]byte("AllowedIP = " + val))

				return writeErr
			}
		} else if c == fmtr.CodeLinuxAddIPRoute {
			var kvArgs stringsext.KVDictString

			if len(args) == 1 {
				var ok bool

				if kvArgs, ok = args[0].(stringsext.KVDictString); !ok {
					return fmt.Errorf("%w; value of type '%s' expected at 0 position of args", invalidArgsErr, typestring.TypeStringForExpr(kvArgs))
				}
			} else if len(args) > 1 {
				return invalidArgsErr
			}

			sep = []byte{'\n'}
			dev := ""

			if val, ok := kvArgs["dev"]; ok {
				dev, _ = val.LastOrZero()
			} else if val, ok := kvArgs["interface"]; ok {
				dev, _ = val.LastOrZero()
			} else {
				return fmt.Errorf("unable format using '%s'; format arguments contain neither 'dev' nor 'interface'", c)
			}

			wFn = func(val string) error {
				_, writeErr := fmt.Fprintf(out, "route add %s dev %s", val, dev)

				return writeErr
			}
		} else {
			return fmt.Errorf("formatter '%s' not supports format code '%s'", typestring.TypeStringFor[fmtr.FormatWriterFn[IP4BlockList]](), c)
		}

		var (
			ch         = make(chan netip.Prefix, 1024)
			wg         = &sync.WaitGroup{}
			routineErr error
		)

		wg.Go(
			func() {
				i := 0

				for {
					select {
					case <-ctx.Done():
						routineErr = context.Cause(ctx)

						return
					case val, ok := <-ch:
						if !ok {
							return
						}

						if i > 0 {
							if _, routineErr = out.Write(sep); routineErr != nil {
								return
							}
						}

						if routineErr = wFn(val.String()); routineErr != nil {
							return
						}

						i++
					}
				}
			},
		)

		var err error

		for _, b := range val {
			p := b.ToPrefixes()

			for i := range p {
				select {
				case <-ctx.Done():
					err = context.Cause(ctx)
				case ch <- p[i]:
				}
			}
		}

		close(ch)
		wg.Wait()

		return errs.Join(err, routineErr)
	}
}

func (v *IP4BlockList) Compact() {
	if v == nil || len(*v) < 2 {
		return
	}

	cp := *v
	ptr := 0

	slices.SortFunc(cp, func(a, b IP4Block) int { return cmp.Compare(a.start, b.start) })

	for next := 1; next < len(cp); next++ {
		if cp[next].start-1 <= cp[ptr].end {
			cp[ptr].end = cp[next].end

			continue
		}

		ptr++

		cp[ptr] = cp[next]
	}

	*v = cp[:ptr+1]
}
