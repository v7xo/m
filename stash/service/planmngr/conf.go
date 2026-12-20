package planmngr

import (
	"errors"
	"fmt"

	"github.com/spf13/pflag"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confacet"
	"rn.m.vo7.io/vo7io/m/gocl/conf/flenv"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/validation"
)

// nolint:tagliatelle,tagalign
type Conf struct {
	SaveRunReportDir string `yaml:"save_run_report_dir" json:"save_run_report_dir"`
	SaveRunReport    bool   `yaml:"save_run_report" json:"save_run_report"`
}

var (
	_ flenv.Conf                       = &Conf{}
	_ flenv.FlagSetBinderPrefixDefault = &Conf{}
	_ flenv.UsePreparer                = &Conf{}
)

func (c *Conf) BindFlagSetPrefixDefault(prefix string, flset *pflag.FlagSet, def confacet.Set) error {
	prefix = flenv.NormalizePrefix(prefix)

	flset.BoolVar(
		&c.SaveRunReport,
		prefix+"save-run-report",
		true,
		"indicates whether to save plan run report each time plan runs")

	flset.StringVar(
		&c.SaveRunReportDir,
		prefix+"save-run-report-dir",
		DefaultRunReportSaveDir,
		"specifies the path to directory to save the plan run report to")

	return nil
}

func (c *Conf) PrepareUse() error { return nil }

func (c *Conf) Validate(vld validation.Validator) (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(c), err), errs.ErrBadArgs)
		}
	}()

	if c.SaveRunReport && c.SaveRunReportDir == "" {
		return errors.New("no path to directory the plan run report to save to")
	}

	return vld.Struct(c)
}
