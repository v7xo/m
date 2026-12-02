//go:build test_unit

package execext_test

import (
	"bytes"
	"context"
	"io"
	"os/exec"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/execext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/ioext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/thelper"
	"rn.m.vo7.io/vo7io/m/gocl/thelper/stdcase"
)

func Test_CmdRun(t *testing.T) {
	thelper.Pre(t)

	tests := map[string]func(*testing.T){
		"cancelContext":      tstCmdRunCancelContext,
		"cancelContextStdin": tstCmdRunCancelContextStdin,
		"closeStdin":         tstCmdRunCloseStdin,
		"collectedLines":     tstCmdRunCollectedLines,
		"discard":            tstCmdRunDiscard,
		"lines":              tstCmdRunLines,
		"raw":                tstCmdRunRaw,
		"rawReader":          tstCmdRunRawReader,
	}

	for n, tst := range tests {
		t.Run(n, tst)
	}
}

func tstCmdRunCancelContextStdin(t *testing.T) {
	ctx, log := thelper.PreLog(t)
	ctx, sig := context.WithCancel(ctx)

	done := make(chan struct{})
	started := make(chan struct{})
	pR, pW := io.Pipe()
	actualErr := error(nil)

	go func() {
		defer close(done)

		cmd := execext.CmdTextOut{
			Log:            log,
			Stdin:          pR,
			Name:           "cat",
			Args:           []string{"-"},
			StdoutMaxLines: execext.DefaultStdoutMaxLines,
			StartCb:        func() { close(started) },
		}

		_, actualErr = cmd.RunCollectedLines(ctx)
	}()

	select {
	case <-ctx.Done():
		pW.Close()
	case <-started:
		sig()
		pW.Close()
	}

	<-done

	stdcase.FailureProps{ShouldFail: true, ShouldFailAsErr: &exec.ExitError{}}.RequireConformError(t, actualErr)
}

func tstCmdRunCloseStdin(t *testing.T) {
	ctx, log := thelper.PreLog(t)

	done := make(chan struct{})
	started := make(chan struct{})
	pR, pW := io.Pipe()
	actualErr := error(nil)

	go func() {
		defer close(done)

		cmd := execext.CmdTextOut{
			Log:            log,
			Stdin:          pR,
			Name:           "cat",
			Args:           []string{"-"},
			StdoutMaxLines: execext.DefaultStdoutMaxLines,
			StartCb:        func() { close(started) },
		}

		_, actualErr = cmd.RunCollectedLines(ctx)
	}()

	select {
	case <-started:
		pW.Close()
	case <-ctx.Done():
		pW.Close()
	}

	<-done

	require.NoError(t, actualErr)
}

func tstCmdRunCancelContext(t *testing.T) {
	ctx, log := thelper.PreLog(t)
	ctx, sig := context.WithCancel(ctx)

	done := make(chan struct{})
	started := make(chan struct{})
	actualErr := error(nil)

	go func() {
		defer close(done)

		cmd := execext.CmdTextOut{
			Log:            log,
			Name:           "sleep",
			Args:           []string{"inf"},
			StdoutMaxLines: execext.DefaultStdoutMaxLines,
			StartCb:        func() { close(started) },
		}

		_, actualErr = cmd.RunCollectedLines(ctx)
	}()

	select {
	case <-started:
		sig()
	case <-ctx.Done():
	}

	<-done

	stdcase.FailureProps{ShouldFail: true, ShouldFailAsErr: &exec.ExitError{}}.RequireConformError(t, actualErr)
}

func tstCmdRunDiscard(t *testing.T) {
	thelper.Pre(t)

	type testCase struct {
		stdcase.CommonProps

		input execext.CmdDiscardOut

		expectedStdoutBytes int64
	}

	cases := map[string]testCase{
		"case00": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: execext.CmdDiscardOut{
				Name: "cat",
				Args: []string{"./test-data/cat_file1.txt"},
			},

			expectedStdoutBytes: 18,
		},
	}

	for name := range cases {
		tc := cases[name]

		t.Run(
			name,
			func(t *testing.T) {
				ctx, log := tc.PreLog(t)
				wg := &sync.WaitGroup{}
				input := tc.input
				actualStdoutBytes := int64(0)

				input.Log = log
				input.EncCb = func(err error, stdoutBytes int64) {
					actualStdoutBytes = stdoutBytes

					wg.Done()
				}

				wg.Add(1)

				actualErr := input.Run(ctx)

				tc.RequireConformError(t, actualErr)

				wg.Wait()

				require.Equal(t, tc.expectedStdoutBytes, actualStdoutBytes)
			})
	}
}

func tstCmdRunRaw(t *testing.T) {
	thelper.Pre(t)

	type testCase struct {
		stdcase.CommonProps

		input       execext.CmdRawOut
		inputStdout io.Writer

		expectedReadContent string
		expectedStdoutBytes int64
	}

	cases := map[string]testCase{
		"case00": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: execext.CmdRawOut{
				Name: "cat",
				Args: []string{"./test-data/cat_file1.txt"},
			},

			expectedReadContent: `line1
line2
line3
`,
			expectedStdoutBytes: 18,
		},

		"case01": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: execext.CmdRawOut{
				Name:   "cat",
				Args:   []string{"./test-data/cat_file1.txt"},
				Stdout: bytes.NewBuffer(nil),
			},

			expectedReadContent: `line1
line2
line3
`,
			expectedStdoutBytes: 18,
		},

		"case02": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: execext.CmdRawOut{
				Name:   "cat",
				Args:   []string{"./test-data/cat_file1.txt"},
				Stdout: io.Discard,
			},

			expectedReadContent: `line1
line2
line3
`,
			expectedStdoutBytes: 18,
		},

		"case03": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,

				ShouldFail:      true,
				ShouldFailIsErr: io.ErrShortWrite,
			},

			input: execext.CmdRawOut{
				Name:   "cat",
				Args:   []string{"./test-data/cat_file1.txt"},
				Stdout: ioext.NewDiscardOverlimit(5, io.Discard, true),
			},

			expectedReadContent: ``,
			expectedStdoutBytes: 5,
		},

		"case04": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,

				ShouldFail:      false,
				ShouldFailIsErr: nil,
			},

			input: execext.CmdRawOut{
				Name:   "cat",
				Args:   []string{"./test-data/cat_file1.txt"},
				Stdout: ioext.NewDiscardOverlimit(5, io.Discard, false),
			},

			expectedReadContent: ``,
			expectedStdoutBytes: 18,
		},
	}

	for name := range cases {
		tc := cases[name]

		t.Run(
			name,
			func(t *testing.T) {
				ctx, log := tc.PreLog(t)
				wg := &sync.WaitGroup{}
				input := tc.input
				actualStdoutBytes := int64(0)

				input.Log = log
				input.EncCb = func(err error, stdoutBytes int64) {
					actualStdoutBytes = stdoutBytes

					wg.Done()
				}

				wg.Add(1)

				actualErr := input.Run(ctx)

				tc.RequireConformError(t, actualErr)

				switch inputStdout := tc.inputStdout.(type) {
				case *bytes.Buffer:
					require.Equal(t, tc.expectedReadContent, inputStdout.String())
				}

				wg.Wait()

				require.Equal(t, tc.expectedStdoutBytes, actualStdoutBytes)
			})
	}
}

func tstCmdRunRawReader(t *testing.T) {
	thelper.Pre(t)

	type testCase struct {
		stdcase.CommonProps

		input       execext.CmdRawOut
		inputStdout io.Writer

		expectedReadErr     stdcase.FailureProps
		expectedReadContent string

		expectedStdoutBytes int64
	}

	cases := map[string]testCase{
		"case00": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: execext.CmdRawOut{
				Name: "cat",
				Args: []string{"./test-data/cat_file1.txt"},
			},

			expectedReadErr: stdcase.FailureProps{
				ShouldFail:      false,
				ShouldFailIsErr: nil,
			},
			expectedReadContent: `line1
line2
line3
`,
			expectedStdoutBytes: 18,
		},

		"case01": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: execext.CmdRawOut{
				Name:   "cat",
				Args:   []string{"./test-data/cat_file1.txt"},
				Stdout: bytes.NewBuffer(nil),
			},

			expectedReadErr: stdcase.FailureProps{
				ShouldFail:      false,
				ShouldFailIsErr: nil,
			},
			expectedReadContent: `line1
line2
line3
`,
			expectedStdoutBytes: 18,
		},

		"case02": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: execext.CmdRawOut{
				Name:   "cat",
				Args:   []string{"./test-data/cat_file1.txt"},
				Stdout: io.Discard,
			},

			expectedReadErr: stdcase.FailureProps{
				ShouldFail:      false,
				ShouldFailIsErr: nil,
			},
			expectedReadContent: `line1
line2
line3
`,
			expectedStdoutBytes: 18,
		},

		"case03": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: execext.CmdRawOut{
				Name:   "cat",
				Args:   []string{"./test-data/cat_file1.txt"},
				Stdout: ioext.NewDiscardOverlimit(5, io.Discard, true),
			},

			expectedReadErr: stdcase.FailureProps{
				ShouldFail:      false,
				ShouldFailIsErr: nil,
			},
			expectedReadContent: `line1
line2
line3
`,
			expectedStdoutBytes: 18,
		},
	}

	for name := range cases {
		tc := cases[name]

		t.Run(
			name,
			func(t *testing.T) {
				ctx, log := tc.PreLog(t)
				wg := &sync.WaitGroup{}
				input := tc.input
				actualStdoutBytes := int64(0)

				input.Log = log
				input.EncCb = func(err error, stdoutBytes int64) {
					actualStdoutBytes = stdoutBytes

					wg.Done()
				}

				wg.Add(1)

				actualReader := input.RunReader(ctx)
				actualReadContent, actualReadErr := io.ReadAll(actualReader)

				tc.expectedReadErr.RequireConformError(t, actualReadErr)
				require.Equal(t, tc.expectedReadContent, string(actualReadContent))

				switch inputStdout := tc.inputStdout.(type) {
				case *bytes.Buffer:
					require.Equal(t, tc.expectedReadContent, inputStdout.String())
				}

				wg.Wait()

				require.Equal(t, tc.expectedStdoutBytes, actualStdoutBytes)
			})
	}
}

func tstCmdRunCollectedLines(t *testing.T) {
	thelper.Pre(t)

	type testCase struct {
		stdcase.CommonProps

		input execext.CmdTextOut

		expectedLines       [][]byte
		expectedStdoutBytes int64
	}

	cases := map[string]testCase{
		"case00": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: execext.CmdTextOut{
				Name:           "cat",
				Args:           []string{"./test-data/cat_file1.txt"},
				StdoutMaxLines: 3,
				ScanBuf:        make([]byte, 6),
			},

			expectedLines:       [][]byte{[]byte("line1"), []byte("line2"), []byte("line3")},
			expectedStdoutBytes: 18,
		},

		"case01": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: execext.CmdTextOut{
				Name:              "cat",
				Args:              []string{"./test-data/cat_file2.txt"},
				StdoutEnoughLines: 4,
				ScanBuf:           make([]byte, 6),
			},

			expectedLines:       [][]byte{[]byte("line1"), []byte("line2"), []byte("line3"), []byte("")},
			expectedStdoutBytes: 24,
		},

		"case02": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,

				ShouldFail:      true,
				ShouldFailIsErr: errs.ErrCmdInvalidStandardOutput,
			},

			input: execext.CmdTextOut{
				Name:              "cat",
				Args:              []string{"./test-data/cat_file1.txt"},
				StdoutMaxLines:    5,
				StdoutMinLines:    4,
				StdoutEnoughLines: 4,
				ScanBuf:           make([]byte, 6),
			},

			expectedLines:       nil,
			expectedStdoutBytes: 18,
		},
	}

	for name := range cases {
		tc := cases[name]

		t.Run(
			name,
			func(t *testing.T) {
				ctx, log := tc.PreLog(t)
				wg := &sync.WaitGroup{}
				input := tc.input
				actualStdoutBytes := int64(0)

				input.Log = log
				input.EncCb = func(err error, stdoutBytes int64) {
					actualStdoutBytes = stdoutBytes

					wg.Done()
				}

				wg.Add(1)

				actualLines, actualErr := input.RunCollectedLines(ctx)

				tc.RequireConformError(t, actualErr)
				require.Equal(t, tc.expectedLines, actualLines)

				wg.Wait()

				require.Equal(t, tc.expectedStdoutBytes, actualStdoutBytes)
			})
	}
}

func tstCmdRunLines(t *testing.T) {
	thelper.Pre(t)

	type testCase struct {
		stdcase.CommonProps

		input execext.CmdTextOut

		expectedSucceededYieldLines []string
		expectedStdoutBytes         int64
	}

	cases := map[string]testCase{
		"case00": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,
			},

			input: execext.CmdTextOut{
				Name:           "cat",
				Args:           []string{"./test-data/cat_file1.txt"},
				StdoutMaxLines: 3,
				ScanBuf:        make([]byte, 6),
			},

			expectedSucceededYieldLines: []string{"line1", "line2", "line3"},
			expectedStdoutBytes:         18,
		},

		"case01.a/ max. lines": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,

				ShouldFail:      true,
				ShouldFailIsErr: errs.ErrCmdInvalidStandardOutput,
			},

			input: execext.CmdTextOut{
				Name:           "cat",
				Args:           []string{"./test-data/cat_file1.txt"},
				StdoutMaxLines: 2,
				ScanBuf:        make([]byte, 6),
			},

			expectedSucceededYieldLines: []string{"line1", "line2"},
			expectedStdoutBytes:         18,
		},

		"case01.b/ max. lines": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,

				ShouldFail:      true,
				ShouldFailIsErr: errs.ErrCmdInvalidStandardOutput,
			},

			input: execext.CmdTextOut{
				Name:           "cat",
				Args:           []string{"./test-data/cat_file1.txt"},
				StdoutMaxLines: 0,
				ScanBuf:        make([]byte, 6),
			},

			expectedSucceededYieldLines: nil,
			expectedStdoutBytes:         6,
		},

		"case02/ min. lines": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,

				ShouldFail:      false,
				ShouldFailIsErr: nil,
			},

			input: execext.CmdTextOut{
				Name:           "cat",
				Args:           []string{"./test-data/cat_file1.txt"},
				StdoutMaxLines: 3,
				StdoutMinLines: 3,
				ScanBuf:        make([]byte, 6),
			},

			expectedSucceededYieldLines: []string{"line1", "line2", "line3"},
			expectedStdoutBytes:         18,
		},

		"case03/ min. lines": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,

				ShouldFail:      true,
				ShouldFailIsErr: errs.ErrCmdInvalidStandardOutput,
			},

			input: execext.CmdTextOut{
				Name:           "cat",
				Args:           []string{"./test-data/cat_file1.txt"},
				StdoutMaxLines: 4,
				StdoutMinLines: 4,
				ScanBuf:        make([]byte, 6),
			},

			expectedSucceededYieldLines: []string{"line1", "line2", "line3"},
			expectedStdoutBytes:         18,
		},

		"case04.a/ enough lines": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,

				ShouldFail:      false,
				ShouldFailIsErr: nil,
			},

			input: execext.CmdTextOut{
				Name:              "cat",
				Args:              []string{"./test-data/cat_file1.txt"},
				StdoutMaxLines:    3,
				StdoutEnoughLines: 3,
				ScanBuf:           make([]byte, 6),
			},

			expectedSucceededYieldLines: []string{"line1", "line2", "line3"},
			expectedStdoutBytes:         18,
		},

		"case04.b/ enough lines": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,

				ShouldFail:      false,
				ShouldFailIsErr: nil,
			},

			input: execext.CmdTextOut{
				Name:              "cat",
				Args:              []string{"./test-data/cat_file1.txt"},
				StdoutMaxLines:    3,
				StdoutEnoughLines: 1,
				ScanBuf:           make([]byte, 6),
			},

			expectedSucceededYieldLines: []string{"line1"},
			expectedStdoutBytes:         6,
		},

		"case04.c/ enough lines": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,

				ShouldFail:      false,
				ShouldFailIsErr: nil,
			},

			input: execext.CmdTextOut{
				Name:              "cat",
				Args:              []string{"./test-data/cat_file1.txt"},
				StdoutMaxLines:    2,
				StdoutEnoughLines: 1,
				ScanBuf:           make([]byte, 6),
			},

			expectedSucceededYieldLines: []string{"line1"},
			expectedStdoutBytes:         6,
		},

		"case04.d/ enough lines": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,

				ShouldFail:      false,
				ShouldFailIsErr: nil,
			},

			input: execext.CmdTextOut{
				Name:              "cat",
				Args:              []string{"./test-data/cat_file1.txt"},
				StdoutMaxLines:    0,
				StdoutEnoughLines: 1,
				ScanBuf:           make([]byte, 6),
			},

			expectedSucceededYieldLines: []string{"line1"},
			expectedStdoutBytes:         6,
		},

		"case04.e/ enough lines": {
			CommonProps: stdcase.CommonProps{
				OmitOnDebug: false,

				ShouldFail:      false,
				ShouldFailIsErr: nil,
			},

			input: execext.CmdTextOut{
				Name:              "cat",
				Args:              []string{"./test-data/cat_file2.txt"},
				StdoutMaxLines:    0,
				StdoutEnoughLines: 1,
				ScanBuf:           make([]byte, 6),
			},

			expectedSucceededYieldLines: []string{"line1"},
			expectedStdoutBytes:         6,
		},
	}

	for name := range cases {
		tc := cases[name]

		t.Run(
			name,
			func(t *testing.T) {
				ctx, log := tc.PreLog(t)
				wg := &sync.WaitGroup{}
				input := tc.input
				actualStdoutBytes := int64(0)

				input.Log = log
				input.EncCb = func(err error, stdoutBytes int64) {
					actualStdoutBytes = stdoutBytes

					wg.Done()
				}

				wg.Add(1)

				actualSucceededYieldLines := []string(nil)
				expectedNextLineNum := 1
				firstActualLineErr := error(nil)

				for actualLineNum, line := range input.RunLines(ctx) {
					require.Equal(t, expectedNextLineNum, actualLineNum)

					expectedNextLineNum++

					if line.HasErr() {
						firstActualLineErr = line.Err()

						break
					}

					actualSucceededYieldLines = append(actualSucceededYieldLines, string(line.MustVal()))
				}

				tc.RequireConformError(t, firstActualLineErr)
				require.Equal(t, tc.expectedSucceededYieldLines, actualSucceededYieldLines)

				wg.Wait()

				require.Equal(t, tc.expectedStdoutBytes, actualStdoutBytes)
			})
	}
}
