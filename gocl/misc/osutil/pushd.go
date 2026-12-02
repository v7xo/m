package osutil

import (
	"fmt"
	"os"
	"path/filepath"
)

func Pushd(wd string) (func() error, error) {
	prevDir, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get current working directory; %w", err)
	}

	switch {
	case wd == "" || wd == ".":
		wd = prevDir
	case !filepath.IsAbs(wd):
		if wd, err = filepath.Abs(wd); err != nil {
			return nil, fmt.Errorf("failed to make path '%s' absolute; %w", wd, err)
		}
	}

	if err = os.Chdir(wd); err != nil {
		return nil, fmt.Errorf("failed to change working directory to '%s'; %w", wd, err)
	}

	return func() error { return os.Chdir(prevDir) }, nil
}
