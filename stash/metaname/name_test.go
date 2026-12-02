//go:build test_unit

package metaname_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/thelper"
	"rn.m.vo7.io/vo7io/m/gocl/thelper/stdcase"
	"rn.m.vo7.io/vo7io/m/stash/metaname"
)

var name_maxName1 = `89012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789A`

func Test_Name(t *testing.T) {
	thelper.Pre(t)

	type testCase struct {
		stdcase.CommonProps

		input metaname.OptionFn

		expectedString string
	}

	ts, err := time.Parse(time.RFC3339, "2026-04-01T12:17:36+03:00")
	require.NoError(t, err)

	ts = ts.UTC()

	cases := map[string]testCase{
		"case00": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: metaname.Option().
				OriginItemName("parent1").
				OriginItemUUID(uuidext.MustParse("10001000-2000-3000-4000-500000000000")).
				PlanName(objectid.MustParse("plan1")).
				PlanUUID(uuidext.MustParse("60001000-7000-8000-9000-a00000000000")).
				PlanRunID("plan-run-id1").
				Timestamp(ts),
			expectedString: "plan1_parent1_60001000700080009000a00000000000_10001000200030004000500000000000_20260401T091736Z_plan-run-id1_0c41f08002000020",
		},
		"case01": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: metaname.Option().
				OriginItemName("p").
				OriginItemUUID(uuidext.MustParse("10001000-2000-3000-4000-500000000000")).
				PlanName(objectid.MustParse("a")).
				PlanUUID(uuidext.MustParse("60001000-7000-8000-9000-a00000000000")).
				PlanRunID("u").
				Timestamp(ts),
			expectedString: "a_p_60001000700080009000a00000000000_10001000200030004000500000000000_20260401T091736Z_u_0141308000000020",
		},
		"case02": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: metaname.Option().
				OriginItemName(name_maxName1).
				OriginItemUUID(uuidext.MustParse("10001000-2000-3000-4000-500000000000")).
				PlanName(objectid.MustParse("b")).
				PlanUUID(uuidext.MustParse("60001000-7000-8000-9000-a00000000000")).
				PlanRunID("u").
				Timestamp(ts),
			expectedString: "b" +
				"_" +
				name_maxName1 +
				"_60001000700080009000a00000000000_10001000200030004000500000000000_20260401T091736Z_u_0141f0ff00000020",
		},
	}

	for tcName := range cases {
		tc := cases[tcName]

		t.Run(
			tcName,
			func(t *testing.T) {
				tc.Pre(t)

				n, err := metaname.New(tc.input)
				require.NoError(t, err)
				require.Equal(t, tc.expectedString, n.String())

				actulN, err := metaname.Parse(tc.expectedString)
				require.NoError(t, err)
				require.Equal(t, n, actulN)
			},
		)
	}
}
