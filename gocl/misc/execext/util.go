package execext

import (
	"bytes"
	"io"
	"strconv"
	"strings"
	"unicode"
)

type wCounter struct {
	e *cmdExecutor
	w io.Writer
}

var _ io.Writer = &wCounter{}

func (w *wCounter) Write(b []byte) (int, error) {
	n, err := w.w.Write(b)

	w.e.cbStdoutBytes += int64(n)

	return n, err
}

type fanout struct {
	w []io.Writer
}

func (f *fanout) do(in io.Reader, inBuf []byte) (read error, writers []error) {
	if len(f.w) == 0 {
		return nil, nil
	}

	var (
		rErr  error
		rN    int
		wErrs = make([]error, len(f.w))
	)

	for rErr == nil {
		rN, rErr = in.Read(inBuf)
		wBuf := inBuf[:rN]

		if len(wBuf) == 0 {
			continue
		}

		succeeded := 0

		for j, w := range f.w {
			if wErrs[j] != nil {
				continue
			}

			wN, wErr := w.Write(wBuf)
			if wErr != nil {
				wErrs[j] = wErr

				continue
			}

			if wN != len(wBuf) {
				wErrs[j] = io.ErrShortWrite

				continue
			}

			succeeded++
		}

		if succeeded == 0 {
			break
		}
	}

	return rErr, wErrs
}

func cmdParamsString(reqSU bool, n string, args []string) string {
	sb := strings.Builder{}
	q := func(val string) string {
		buf := make([]rune, 0, 32) // nolint:mnd,revive
		needQuote := false

		for _, sym := range val {
			switch {
			case sym == '"' || sym == '\\':
				buf = append(buf, '\\', sym)

				needQuote = true
			case unicode.IsSpace(sym):
				buf = append(buf, sym)

				needQuote = true
			default:
				buf = append(buf, sym)
			}
		}

		if needQuote {
			buf = append(buf, '"', '"')

			copy(buf[1:], buf)

			buf[0] = '"'
		}

		return string(buf)
	}

	sb.WriteByte('(')

	sb.WriteString("su: ")
	sb.WriteString(strconv.FormatBool(reqSU))

	sb.WriteString(", [")

	sb.WriteString(q(n))

	for i := range args {
		sb.WriteByte(' ')
		sb.WriteString(q(args[i]))
	}

	sb.WriteString("])")

	return sb.String()
}

func scanZeroByteLines(d []byte, eof bool) (advance int, token []byte, err error) {
	if eof && len(d) == 0 {
		return 0, nil, nil
	}

	if i := bytes.IndexByte(d, 0); i >= 0 {
		return i + 1, d[0:i], nil
	} else if eof {
		return len(d), d, nil
	}

	return 0, nil, nil
}
