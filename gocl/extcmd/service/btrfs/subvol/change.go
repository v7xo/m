package subvol

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

const (
	changeParsePatternSubexpInode   = "inode"
	changeParsePatternSubexpPath    = "path"
	changeParsePatternSubexpTrailer = "trailer"
	changeParsePatternSubexpGen     = "gen"

	changeParsePattern = `` +
		`(flags\s+[^\s]+\s+(?P<` + changeParsePatternSubexpPath + `>[\pL\pN\pZ\pP\pS]+))|` +
		`(gen\s+(?P<` + changeParsePatternSubexpGen + `>[0-9]+))|` +
		`(inode\s+(?P<` + changeParsePatternSubexpInode + `>[0-9]+))|` +
		`(transid [^0-9]*(?P<` + changeParsePatternSubexpTrailer + `>[0-9]+))`
)

var (
	changeParseRegexp   = regexp.MustCompile(changeParsePattern)
	changeFieldsParsers = []changeFieldParser{
		{
			name:      changeParsePatternSubexpGen,
			subexpIdx: changeParseRegexp.SubexpIndex(changeParsePatternSubexpGen),
			fn: func(in []byte, item *Change) error {
				val, parseErr := strconv.ParseInt(string(in), 10, 64)
				if parseErr != nil {
					return fmt.Errorf("%w; failed to parse '%s' as int64; %w", errs.ErrInvalidSyntax, in, parseErr)
				}

				item.Generation = val

				return nil
			},
		},
		{
			name:      changeParsePatternSubexpInode,
			subexpIdx: changeParseRegexp.SubexpIndex(changeParsePatternSubexpInode),
			fn: func(in []byte, item *Change) error {
				val, parseErr := strconv.ParseInt(string(in), 10, 64)
				if parseErr != nil {
					return fmt.Errorf("%w; failed to parse '%s' as int64; %w", errs.ErrInvalidSyntax, in, parseErr)
				}

				item.Inode = val

				return nil
			},
		},
		{
			name:      changeParsePatternSubexpPath,
			subexpIdx: changeParseRegexp.SubexpIndex(changeParsePatternSubexpPath),
			fn: func(in []byte, item *Change) error {
				const maxLen = 4096

				if len(in) > maxLen {
					return fmt.Errorf("%w; too long, max. allowed is '%d'", errs.ErrInvalidSyntax, maxLen)
				}

				item.Path = string(in)

				return nil
			},
		},
		{
			name:      changeParsePatternSubexpTrailer,
			subexpIdx: changeParseRegexp.SubexpIndex(changeParsePatternSubexpTrailer),
			fn: func(in []byte, item *Change) error {
				val, parseErr := strconv.ParseInt(string(in), 10, 64)
				if parseErr != nil {
					return fmt.Errorf("%w; failed to parse '%s' as int64; %w", errs.ErrInvalidSyntax, in, parseErr)
				}

				item.TrailerTxIDMarker = &val

				return nil
			},
		},
	}
)

type (
	Change struct {
		TrailerTxIDMarker *int64
		Path              string
		Inode             int64
		Generation        int64
	}

	changeFieldParser struct {
		fn        func(in []byte, item *Change) error
		name      string
		subexpIdx int
	}
)

func (v *Change) FromBtrfsSubvolumeFindNewOutputLine(in []byte) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	if in == nil {
		if v == nil {
			return nil
		}

		*v = Change{}

		return nil
	} else if len(in) == 0 {
		*v = Change{}

		return nil
	}

	cp := Change{}
	m := changeParseRegexp.FindAllSubmatch(in, -1)
	parsedFields := map[string]struct{}{}

	for i := range len(changeFieldsParsers) {
		fparser := changeFieldsParsers[i]

		for j, v := range m {
			if len(v[fparser.subexpIdx]) != 0 {
				parsedFields[fparser.name] = struct{}{}

				if err = fparser.fn(v[fparser.subexpIdx], &cp); err != nil {
					return fmt.Errorf("failed to parse field '%s' in text '%s'; %w", fparser.name, stringsext.TruncateDefault(string(in)), err)
				}

				m = slices.Delete(m, j, j+1)

				break
			}
		}
	}

	if cp.TrailerTxIDMarker != nil {
		for n := range parsedFields {
			if n == changeParsePatternSubexpTrailer {
				continue
			}

			return fmt.Errorf("%w; field '%s' unexpected in text '%s'", errs.ErrInvalidSyntax, n, stringsext.TruncateDefault(string(in)))
		}

		*v = cp

		return nil
	}

	if _, ok := parsedFields[changeParsePatternSubexpInode]; !ok {
		return fmt.Errorf("%w; no field '%s' in text '%s'", errs.ErrInvalidSyntax, changeParsePatternSubexpInode, stringsext.TruncateDefault(string(in)))
	}

	if _, ok := parsedFields[changeParsePatternSubexpPath]; !ok {
		return fmt.Errorf("%w; no field '%s' in text '%s'", errs.ErrInvalidSyntax, changeParsePatternSubexpPath, stringsext.TruncateDefault(string(in)))
	}

	*v = cp

	return nil
}

func (v *Change) writeString(sb *strings.Builder) {
	if v == nil {
		sb.WriteString(placeholder.Nil)
	}

	sb.WriteByte('(')

	if v.TrailerTxIDMarker == nil {
		sb.WriteString("inode: ")
		sb.WriteString(stringsext.FormatInt(v.Inode))

		sb.WriteString(", path: ")
		sb.WriteString(placeholder.UnspecifiedIfEmpty(v.Path))

		sb.WriteString(", generation: ")
		sb.WriteString(stringsext.FormatInt(v.Generation))
	} else {
		sb.WriteString("tx ID: ")
		sb.WriteString(stringsext.FormatIntPtr(v.TrailerTxIDMarker))
	}

	sb.WriteByte(')')
}

func (v Change) String() string {
	sb := &strings.Builder{}

	v.writeString(sb)

	return sb.String()
}

type ChangeList []Change

func (v ChangeList) String() string {
	if v == nil {
		return placeholder.Nil
	}

	sb := &strings.Builder{}

	sb.WriteByte('[')

	sb.WriteString("count: ")
	sb.WriteString(stringsext.FormatInt(len(v)))

	for i := range len(v) {
		sb.WriteString(", ")

		if i == 16 {
			sb.WriteRune(stringsext.TruncateElipsisSym)

			break
		}

		v[i].writeString(sb)
	}

	sb.WriteByte(']')

	return sb.String()
}

// nolint:gocognit
func (v *ChangeList) FromBtrfsSubvolumeFindNewOutputReader(in io.Reader, trailerRequired bool) (err error) {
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

	cp := ChangeList(nil)
	lineCounter := 0
	s := bufio.NewScanner(in)
	trailerOccurred := false

	for s.Scan() {
		lineCounter++

		if trailerOccurred {
			return fmt.Errorf("%w; line '%d' is unexpected due to trailer line occurred previously", errs.ErrInvalidSyntax, lineCounter)
		}

		item := Change{}

		if itemErr := item.FromBtrfsSubvolumeFindNewOutputLine(s.Bytes()); itemErr != nil {
			return fmt.Errorf("failed to parse line '%d'; %w", lineCounter, itemErr)
		}

		trailerOccurred = trailerOccurred || item.TrailerTxIDMarker != nil

		if item.TrailerTxIDMarker == nil {
			cp = append(cp, item)
		}
	}

	if err = s.Err(); err != nil {
		return fmt.Errorf("error occurred while scanning reader; %w", err)
	}

	if !trailerOccurred && trailerRequired {
		return fmt.Errorf("%w; no trailer line whereas it required", errs.ErrInvalidSyntax)
	}

	*v = cp

	return nil
}
