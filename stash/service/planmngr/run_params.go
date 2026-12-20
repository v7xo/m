package planmngr

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/pflag"

	"rn.m.vo7.io/vo7io/m/gocl/conf/flenv"
	"rn.m.vo7.io/vo7io/m/gocl/misc/etag"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/validation"
	"rn.m.vo7.io/vo7io/m/gocl/value/enum"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/internal/polynamespace"
	"rn.m.vo7.io/vo7io/m/stash/metaname"
	stash_model "rn.m.vo7.io/vo7io/m/stash/model"
)

// nolint:tagliatelle,tagalign
type RunParams struct {
	_ poly.Name[polynamespace.PlanService, poly.AsTag] `polylocal:"run_params"`

	NameID            objectid.ID `yaml:"name_id" json:"name_id"`
	Comment           string      `yaml:"comment,omitempty" json:"comment,omitempty"`
	RunID             string      `yaml:"run_id,omitempty" json:"run_id,omitempty"`
	nameID            string
	etag              string
	stages            string
	Stages            enum.ListOf[stash_model.Stage] `yaml:"stages,omitempty" json:"stages,omitempty"`
	ETag              etag.ETag                      `yaml:"etag,omitempty" json:"etag,omitempty"`
	DryRun            bool                           `yaml:"dry_run" json:"dry_run"`
	NotAcquireRunLock bool                           `yaml:"not_acquire_run_lock" json:"not_acquire_run_lock"`
	Progress          bool                           `yaml:"progress" json:"progress"`
}

var (
	_ flenv.Conf                = &RunParams{}
	_ flenv.FlagSetBinderPrefix = &RunParams{}
	_ flenv.UsePreparer         = &RunParams{}

	_ = poly.MustRegister[RunParams]()
)

func (c *RunParams) BindFlagSetPrefix(prefix string, flset *pflag.FlagSet) error {
	prefix = flenv.NormalizePrefix(prefix)

	flset.BoolVar(
		&c.NotAcquireRunLock,
		prefix+"not-acquire-lock",
		false,
		"indicates whether to acquire lock before run the plan"+
			"\n\tused to avoid simultaneous run of same plan")

	flset.BoolVar(
		&c.Progress,
		prefix+"progress",
		true,
		"indicates whether to report a progress")

	flset.BoolVar(
		&c.DryRun,
		prefix+"dry-run",
		false,
		"indicates whether to run in 'dry run' mode"+
			"\n\tsuch mode assumes that no any write opeations on storage will be performed (no new snapshot, no snapshot/replica deletion, etc)")

	flset.StringVar(
		&c.nameID,
		prefix+"name-id",
		"",
		"name ID of plan to run")

	flset.StringVar(
		&c.etag,
		prefix+"etag",
		"",
		"version (e-tag) of plan (base64 format)"+
			"\n\tif not specified then current version will be used"+
			"\n\tused to ensure miss of changes in plan on start to run")

	flset.StringVar(
		&c.Comment,
		prefix+"comment",
		"",
		"any text to be added to run report")

	flset.StringVar(
		&c.stages,
		prefix+"stages",
		strings.Join(enum.Names[stash_model.Stage](), ","),
		"comma separated list of stages to run"+
			"\n\tstages '"+stash_model.StagePre.String()+"', '"+stash_model.StagePost.String()+"' are both always to run and no need to specify it")

	flset.StringVar(
		&c.RunID,
		prefix+"run-id",
		"",
		"special identifier of this run session:"+
			"\n\t* used as part of name of snapshot being created"+
			"\n\t* used as an idempotency key"+
			"\n\t* generated if not specified explicitly"+
			"\n\t* must conform:"+
			"\n\t\t* max. length "+strconv.FormatInt(int64(metaname.PartPlanRunID.MaxLen()), 10)+" symbol(s)"+
			"\n\t\t* used symbols in range [A-Za-z0-9]")

	return nil
}

func (c *RunParams) PrepareUse() error {
	if c == nil {
		return nil
	}

	if err := c.NameID.FromString(c.nameID); err != nil {
		return err
	}

	if err := c.ETag.FromBase64(c.etag); err != nil {
		return err
	}

	if err := c.Stages.FromValsNamesString(c.stages); err != nil {
		return err
	}

	return nil
}

func (c *RunParams) Validate(v validation.Validator) (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(c), err), errs.ErrBadArgs)
		}
	}()

	if c.nameID == "" && c.NameID.IsZero() {
		return errors.New("no name ID of plan to run")
	}

	if len(c.RunID) > metaname.PartPlanRunID.MaxLen() {
		return errors.New("run ID too long")
	}

	return v.Struct(c)
}

func (v RunParams) String() string {
	return "(" + v.NameID.String() +
		", etag: " + v.ETag.String() +
		", run ID: " + placeholder.UnspecifiedIfEmpty(v.RunID) +
		", dry run: " + strconv.FormatBool(v.DryRun) + ")"
}
