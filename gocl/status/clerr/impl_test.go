//go:build test_unit

package clerr_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/status/clerr"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/status/level"
	"rn.m.vo7.io/vo7io/m/gocl/status/opstatus"
	"rn.m.vo7.io/vo7io/m/gocl/thelper"
	"rn.m.vo7.io/vo7io/m/gocl/thelper/stdcase"
)

func Test_Wrap(t *testing.T) {
	thelper.Pre(t)

	type testCase struct {
		Chain      error
		IsOpTarget error

		ExpectedErrorString string
		ExpectedLevel       level.Name
		ExpectedOpStatus    opstatus.Name
		stdcase.CommonProps
		ExpectedIsOpResult bool
	}

	const (
		existingErr1Msg  = "error1"
		existingCLErrMsg = "error2"
	)

	var (
		existingErr1  = errors.New(existingErr1Msg)
		existingCLErr = clerr.ErrStatusLevelf(opstatus.NotFound, level.Debug, existingCLErrMsg)
	)

	cases := map[string]testCase{
		"case00: declared error wrapped with CL error": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			Chain:      clerr.Wrap(existingErr1),
			IsOpTarget: existingErr1,

			ExpectedIsOpResult:  true,
			ExpectedOpStatus:    opstatus.Fail,
			ExpectedLevel:       level.Error,
			ExpectedErrorString: existingErr1Msg,
		},
		"case01: change level and status": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			Chain:      clerr.Wrap(existingErr1).WithStatusLevel(opstatus.IdempotencyViolation, level.Warn),
			IsOpTarget: existingErr1,

			ExpectedIsOpResult:  true,
			ExpectedOpStatus:    opstatus.IdempotencyViolation,
			ExpectedLevel:       level.Warn,
			ExpectedErrorString: fmt.Sprintf("[ %s %s ] %s", level.Warn, opstatus.IdempotencyViolation, existingErr1Msg),
		},
		"case02: wrapping with standard fmt.Errorf": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			Chain:      fmt.Errorf("some wrapping text; %w", clerr.Wrap(existingErr1).WithLevel(level.Warn)),
			IsOpTarget: existingErr1,

			ExpectedIsOpResult:  true,
			ExpectedOpStatus:    opstatus.Fail,
			ExpectedLevel:       level.Warn,
			ExpectedErrorString: fmt.Sprintf("some wrapping text; [ %s %s ] %s", level.Warn, opstatus.Fail, existingErr1Msg),
		},
		"case03: wrapping with standard fmt.Errorf + change status": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			Chain:      fmt.Errorf("some wrapping text; %w", clerr.Errf("unexpected error; foo: %d; %w", 10, existingErr1).WithStatus(opstatus.Cancel)),
			IsOpTarget: existingErr1,

			ExpectedIsOpResult:  true,
			ExpectedOpStatus:    opstatus.Cancel,
			ExpectedLevel:       level.Error,
			ExpectedErrorString: fmt.Sprintf("some wrapping text; [ %s %s ] unexpected error; foo: 10; %s", level.Error, opstatus.Cancel, existingErr1Msg),
		},
		"case04: existing CL error": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			Chain:      existingCLErr,
			IsOpTarget: existingCLErr,

			ExpectedIsOpResult:  true,
			ExpectedOpStatus:    opstatus.NotFound,
			ExpectedLevel:       level.Debug,
			ExpectedErrorString: fmt.Sprintf("[ %s %s ] %s", level.Debug, opstatus.NotFound, existingCLErrMsg),
		},
		"case05: declared CL error wrapped with new CL error": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			Chain:      clerr.WrapStatus(opstatus.IdempotencyViolation, existingCLErr).WithLevel(level.Error),
			IsOpTarget: existingCLErr,

			ExpectedIsOpResult:  true,
			ExpectedOpStatus:    opstatus.IdempotencyViolation,
			ExpectedLevel:       level.Error,
			ExpectedErrorString: fmt.Sprintf("[ %s %s ] %s", level.Error, opstatus.IdempotencyViolation, existingCLErr.Error()),
		},
	}

	for tcName := range cases {
		tc := cases[tcName]

		t.Run(
			tcName,
			func(t *testing.T) {
				tc.PreLog(t)

				isOpRes := errors.Is(tc.Chain, tc.IsOpTarget)
				require.Equal(t, tc.ExpectedIsOpResult, isOpRes)
				require.Equal(t, tc.ExpectedOpStatus, errs.TranslateStatus(tc.Chain))
				require.Equal(t, tc.ExpectedLevel, errs.TranslateLevel(tc.Chain))
				require.Equal(t, tc.ExpectedErrorString, tc.Chain.Error())
			},
		)
	}
}
