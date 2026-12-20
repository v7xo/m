package cliupgrade

import "rn.m.vo7.io/vo7io/m/gocl/toolinst"

const (
	LogScope = "stash_cliupgrade"

	installScriptFile = "stashcli_upgrade.sh"
)

var stashCLIToolNameID = toolinst.MustParseToolNameID("stashcli")
