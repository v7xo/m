package servicestub

import (
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/fmtr"
	"rn.m.vo7.io/vo7io/m/gocl/misc/contextext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
	"rn.m.vo7.io/vo7io/m/stash/service/cliplan"
	"rn.m.vo7.io/vo7io/m/stash/service/cliupgrade"
	fs_model "rn.m.vo7.io/vo7io/m/stash/storage/fs/model"
)

func MakeCLIUpgrade(c confset.Set, l logext.Logger) (cliupgrade.CLIUpgrade, error) {
	return cliupgrade.Option().Log(l).Make()
}

// MakeCLIPlan creates and configures a CLI controller for Stash plan operations.
//
// This function initializes a CLI controller by:
//   - Creating a plan manager using MakePlanManager
//   - Creating CLI output formatters using MakeCLIOutputFormatters
//   - uilding a new CLI controller with the configured dependencies
//
// Parameters:
//   - c: Configuration set containing all necessary configuration
//   - l: Logger for diagnostic messages
//
// Returns:
//   - A configured [cliplan.CLIPlan] instance ready for use
//   - An error if any component fails to initialize
//
// The function chains together the creation of:
//   - Plan manager ([MakePlanManager])
//   - Output formatters ([MakeCLIOutputFormatters])
//   - CLI controller ([cliplan.New])
func MakeCLIPlan(c confset.Set, l logext.Logger) (cliplan.CLIPlan, error) {
	outputFmtrs, err := MakeCLIOutputFormatters(c, l)
	if err != nil {
		return nil, err
	}

	opts := cliplan.Option().
		ConfSet(c).
		OutputFormatters(outputFmtrs).
		Log(l)

	cliConf, err := c.Confs().Get[*cliplan.Conf]()
	if err != nil {
		return nil, err
	}

	switch {
	case cliConf.Context.IsLocal():
		planMngr, err := MakePlanManager(c, l)
		if err != nil {
			return nil, err
		}

		opts = opts.PlanManager(planMngr)
	case cliConf.Context.IsDaemon():
		planClient, err := MakeGRPCPlanClient(c, l)
		if err != nil {
			return nil, err
		}

		opts = opts.PlanClient(planClient)
	default:
		return nil, fmt.Errorf("%w; unknown/unsupported context '%s'", errs.ErrNotSupported, cliConf.Context)
	}

	return cliplan.New(opts)
}

// MakeCLIOutputFormatters creates and configures a formatter set for CLI output.
//
// This function initializes a formatter set based on the configured output format
// from the configuration. It registers the appropriate formatters for different
// output formats (YAML, JSON, String) and returns a fully configured *fmtr.Set
// that can be used to format CLI output.
//
// Parameters:
//   - c: Configuration set containing output format configuration
//   - l: Logger for diagnostic messages
//
// Returns:
//   - A configured *fmtr.Set instance ready for formatting CLI output
//   - An error if configuration is invalid or format is not supported
//
// Supported formats:
//   - YAML: Registers formatters for fs_model.PlanList, model.PlanList and report.PlanRun
//   - String: Registers formatters for fs_model.PlanList, model.PlanList and report.PlanRun
//   - JSON: Registers formatters for report.PlanRun
//
// The function handles the mapping between domain models and storage models where
// needed (e.g., model.PlanList to fs_model.PlanList).
func MakeCLIOutputFormatters(c confset.Set, l logext.Logger) (*fmtr.Set, error) {
	conf, err := c.Confs().Get[*fmtr.OutputFormatConf]()
	if errors.Is(err, errs.ErrNotFound) {
		l.Warn(contextext.AppShutdownOrBg()).Err(err).Msgf("no required configuration of output formatting, default formatters set will be used")

		return fmtr.Default(), nil
	} else if err != nil {
		return nil, err
	}

	newSet := fmtr.NewSet()

	switch conf.Code {
	case fmtr.CodeYAML, fmtr.CodeText:
		if conf.Code == fmtr.CodeYAML {
			newSet = newSet.
				Register(fmtr.Option[fs_model.PlanList]()).
				Register(fmtr.Option[model.PlanBriefList]()).
				Register(fmtr.Option[model.PlanList]().Map(func(in model.PlanList) (o fs_model.PlanList, _ error) { return o, o.FromDomain(in) }))
		}

		newSet = newSet.Register[report.PlanRun]()
	case fmtr.CodeJSON, fmtr.CodeUnspecified, fmtr.CodeLinuxAddIPRoute, fmtr.CodeWGAllowedIP, fmtr.CodeWGConfAllowedIP:
		fallthrough
	default:
		return nil, fmt.Errorf("%w; specified output format '%s' not supported", errs.ErrNotSupported, conf.Code)
	}

	var args []any

	if len(conf.Args) != 0 {
		args = []any{conf.Args}
	}

	return newSet.Make(conf.Code, args...)
}
