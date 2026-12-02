//go:build test_unit

package slocator_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
	"rn.m.vo7.io/vo7io/m/gocl/thelper"
	"rn.m.vo7.io/vo7io/m/gocl/thelper/stdcase"
)

func Test_VisitEval(t *testing.T) {
	thelper.Pre(t)

	type testCase struct {
		stdcase.CommonProps

		input             slocator.Locator
		expectedVititEval string
		expectedAllOrder  string
	}

	evalFn := func(i int, l *slocator.Locator, b []string) (string, error) {
		sb := &strings.Builder{}

		sb.WriteString(stringsext.FormatInt(i))
		sb.WriteRune(':')
		sb.WriteString(l.NameID.AsString())

		sb.WriteString("( ")

		for i := range len(b) {
			if i != 0 {
				sb.WriteString(", ")
			}

			sb.WriteString(b[i])
		}

		sb.WriteString(" )")

		return sb.String(), nil
	}

	cases := map[string]testCase{
		"case0": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: slocator.Locator{
				NameID: objectid.MustParse("l0"),
				Backend: slocator.LocatorList{
					slocator.Locator{
						NameID: objectid.MustParse("l1_a"),
					},
					slocator.Locator{
						NameID: objectid.MustParse("l1_b"),
						Backend: slocator.LocatorList{
							slocator.Locator{
								NameID: objectid.MustParse("l2_a"),
							},
							slocator.Locator{
								NameID: objectid.MustParse("l2_b"),
								Backend: slocator.LocatorList{
									slocator.Locator{
										NameID: objectid.MustParse("l3_a"),
									},
								},
							},
						},
					},
					slocator.Locator{
						NameID: objectid.MustParse("l1_c"),
					},
				},
			},

			expectedVititEval: "6:l0( 5:l1_a(  ), 4:l1_b( 3:l2_a(  ), 2:l2_b( 1:l3_a(  ) ) ), 0:l1_c(  ) )",
			expectedAllOrder:  "l0, l1_a, l1_b, l1_c, l2_a, l2_b, l3_a",
		},
		"case1": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: slocator.Locator{
				NameID: objectid.MustParse("l0"),
			},

			expectedVititEval: "0:l0(  )",
			expectedAllOrder:  "l0",
		},
		"case2": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: slocator.Locator{
				NameID: objectid.MustParse("l0"),
				Backend: slocator.LocatorList{
					slocator.Locator{
						NameID: objectid.MustParse("l1_a"),
						Backend: slocator.LocatorList{
							slocator.Locator{
								NameID: objectid.MustParse("l2_a"),
								Backend: slocator.LocatorList{
									slocator.Locator{
										NameID: objectid.MustParse("l3_a"),
										Backend: slocator.LocatorList{
											slocator.Locator{
												NameID: objectid.MustParse("l4_a"),
											},
										},
									},
								},
							},
						},
					},
					slocator.Locator{
						NameID: objectid.MustParse("l1_b"),
						Backend: slocator.LocatorList{
							slocator.Locator{
								NameID: objectid.MustParse("l2_b"),
								Backend: slocator.LocatorList{
									slocator.Locator{
										NameID: objectid.MustParse("l3_b"),
										Backend: slocator.LocatorList{
											slocator.Locator{
												NameID: objectid.MustParse("l4_b"),
											},
										},
									},
								},
							},
						},
					},
				},
			},

			expectedVititEval: "8:l0( 7:l1_a( 6:l2_a( 5:l3_a( 4:l4_a(  ) ) ) ), 3:l1_b( 2:l2_b( 1:l3_b( 0:l4_b(  ) ) ) ) )",
			expectedAllOrder:  "l0, l1_a, l1_b, l2_a, l2_b, l3_a, l3_b, l4_a, l4_b",
		},
	}

	for tcName := range cases {
		tc := cases[tcName]

		t.Run(
			tcName,
			func(t *testing.T) {
				thelper.Pre(t)

				actualVisitEval, err := tc.input.VisitEval(evalFn)
				tc.RequireConformError(t, err)

				if tc.ShouldFail {
					return
				}

				require.Equal(t, tc.expectedVititEval, actualVisitEval)

				expectedUpperIndex, parseErr := strconv.ParseInt(tc.expectedVititEval[:strings.Index(tc.expectedVititEval, ":")], 10, 64)
				require.NoError(t, parseErr)

				actualCount := int64(0)
				actualAllOrder := &strings.Builder{}

				for i, l := range tc.input.All() {
					actualCount++

					if i != 0 {
						actualAllOrder.WriteString(", ")
					}

					actualAllOrder.WriteString(l.NameID.AsString())
				}

				require.Equal(t, expectedUpperIndex+1, actualCount)
				require.Equal(t, expectedUpperIndex+1, int64(tc.input.AllCount()))
				require.Equal(t, tc.expectedAllOrder, actualAllOrder.String())
			})
	}
}
