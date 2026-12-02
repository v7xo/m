package fs

import "rn.m.vo7.io/vo7io/m/stash/storage"

const (
	DefaultDir                   = storage.DefaultFileSystemStorageDir
	DefaultDirRelPlan            = "plan"
	DefaultDirRelExportedStorage = "expstorage"

	FileBaseNameSuffixPlan            = ".plan"
	FileBaseNameSuffixExportedStorage = ".expstorage"

	YAMLFileExtension = ".yaml"
	YMLFileExtension  = ".yml"

	LogScope = "stash_storage_fs"
)
