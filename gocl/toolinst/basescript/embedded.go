package basescript

import (
	"embed"
)

const embeddedRootDirName = "embedded"

//go:embed embedded/*
var embedded embed.FS
