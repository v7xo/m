package toolinst

import (
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type instParams struct {
	installerSet       InstallerSet
	cacheDir           string
	targetBinDir       string
	targetContainerDir string
	targetIncludeDir   string
	targetScriptDir    string
	tmpDir             string
	nameID             ToolNameID
	versSpec           ToolVersionSpec
	noCache            bool
	validated          bool
}

func (v *instParams) Validate() (err error) {
	if v == nil || v.validated {
		return nil
	}

	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.nameID.IsZero() {
		return errors.New("no tool name ID supplied")
	}

	if v.installerSet == nil {
		return errors.New("no installers set supplied (nil)")
	}

	if v.targetContainerDir == "" {
		return errors.New("no target container directory supplied")
	}

	if v.targetScriptDir == "" {
		return errors.New("no target scripts directory supplied")
	}

	if v.targetIncludeDir == "" {
		return errors.New("no target inclusions directory supplied")
	}

	if v.targetBinDir == "" {
		return errors.New("no target binaries directory supplied")
	}

	if v.versSpec.IsUnspecified() {
		return errors.New("no tool version specifier supplied")
	}

	v.validated = true

	return nil
}

func (v *instParams) InstallerSet() InstallerSet       { return v.installerSet }
func (v *instParams) NoCache() bool                    { return v.noCache }
func (v *instParams) ToolNameID() ToolNameID           { return v.nameID }
func (v *instParams) ToolVersionSpec() ToolVersionSpec { return v.versSpec }

func (v *instParams) CacheDir() string           { return v.cacheDir }
func (v *instParams) TargetBinDir() string       { return v.targetBinDir }
func (v *instParams) TargetContainerDir() string { return v.targetContainerDir }
func (v *instParams) TargetIncludeDir() string   { return v.targetIncludeDir }
func (v *instParams) TargetScriptDir() string    { return v.targetScriptDir }
func (v *instParams) TmpDir() string             { return v.tmpDir }

func (v *instParams) String() string {
	if v == nil {
		return placeholder.Nil
	}

	return typestring.TypeStringForExpr(v)
}

func (v *instParams) GenerateEnviron() []string {
	if v == nil {
		return nil
	}

	res := []string{}

	if v.cacheDir != "" {
		res = append(res, "INST_CACHE_DIR="+v.cacheDir)
	}

	if v.tmpDir != "" {
		res = append(res, "INST_TMP_DIR="+v.tmpDir)
	}

	if v.noCache {
		res = append(res, "INST_NO_CACHE=1")
	}

	res = append(
		res,
		"INST_TARGET_BIN_DIR="+v.targetBinDir,
		"INST_TARGET_CONTAINER_DIR="+v.targetContainerDir,
		"INST_TARGET_INCLUDE_DIR="+v.targetIncludeDir,
		"INST_TARGET_SCRIPT_DIR="+v.targetScriptDir,
		"INST_TOOL_NAME_ID="+v.nameID.AsString(),
		"INST_TOOL_VERSION_SPEC="+v.versSpec.String(),
	)

	return res
}

type instParamsOptionFn func(*instParams) error

func (o instParamsOptionFn) CopyFrom(val InstallParamsGetter) instParamsOptionFn {
	return fopt.Chain(
		o,
		func(t *instParams) {
			switch valTyped := val.(type) {
			case nil:
				return
			case *instParams:
				*t = *valTyped
			default:
				*t = instParams{
					cacheDir:           val.CacheDir(),
					installerSet:       val.InstallerSet(),
					targetBinDir:       val.TargetBinDir(),
					targetContainerDir: val.TargetContainerDir(),
					targetIncludeDir:   val.TargetIncludeDir(),
					targetScriptDir:    val.TargetScriptDir(),
					tmpDir:             val.TmpDir(),
					nameID:             val.ToolNameID(),
					versSpec:           val.ToolVersionSpec(),
				}
			}
		})
}

func (o instParamsOptionFn) InstallerSet(val InstallerSet) instParamsOptionFn {
	return fopt.Chain(o, func(t *instParams) { t.installerSet = val })
}

func (o instParamsOptionFn) TargetSameDir(val string) instParamsOptionFn {
	return fopt.Chain(
		o,
		func(t *instParams) {
			t.targetBinDir = val
			t.targetContainerDir = val
			t.targetIncludeDir = val
			t.targetScriptDir = val
		})
}

func (o instParamsOptionFn) TargetScriptDir(val string) instParamsOptionFn {
	return fopt.Chain(o, func(t *instParams) { t.targetScriptDir = val })
}

func (o instParamsOptionFn) CacheDir(val string) instParamsOptionFn {
	return fopt.Chain(o, func(t *instParams) { t.cacheDir = val })
}

func (o instParamsOptionFn) TargetIncludeDir(val string) instParamsOptionFn {
	return fopt.Chain(o, func(t *instParams) { t.targetIncludeDir = val })
}

func (o instParamsOptionFn) TargetBinDir(val string) instParamsOptionFn {
	return fopt.Chain(o, func(t *instParams) { t.targetBinDir = val })
}

func (o instParamsOptionFn) TargetContainerDir(val string) instParamsOptionFn {
	return fopt.Chain(o, func(t *instParams) { t.targetContainerDir = val })
}

func (o instParamsOptionFn) TmpDir(val string) instParamsOptionFn {
	return fopt.Chain(o, func(t *instParams) { t.tmpDir = val })
}

func (o instParamsOptionFn) VersionSpec(val ToolVersionSpec) instParamsOptionFn {
	return fopt.Chain(o, func(t *instParams) { t.versSpec = val })
}

func (o instParamsOptionFn) NameID(val ToolNameID) instParamsOptionFn {
	return fopt.Chain(o, func(t *instParams) { t.nameID = val })
}

func (o instParamsOptionFn) Make() (_ InstallParamsGetter, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[*instParams](), err)
		}
	}()

	ret := &instParams{
		versSpec:     ToolVersionConstraintLatest,
		installerSet: ZeroInstallerSet(),
	}
	if err = fopt.Apply(ret, o); err != nil {
		return nil, err
	}

	if err = ret.Validate(); err != nil {
		return nil, err
	}

	return ret, nil
}

func (o instParamsOptionFn) MustMake() InstallParamsGetter {
	ret, err := o.Make()
	if err != nil {
		panic(err)
	}

	return ret
}

func InstallParams() instParamsOptionFn { return fopt.Nop[instParams] }
