package beta_thelper

import (
	"context"
	"os"
	"path/filepath"

	clext_modl "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	"rn.m.vo7.io/vo7io/m/gocl/misc/osutil"
)

type ChangeAction interface {
	isChangeAction()

	ObjectPath() string
	Do(ctx context.Context, mountPoint string) error
}

type ChangeActionNop struct{}

var _ ChangeAction = ChangeActionNop{}

func (ChangeActionNop) isChangeAction() {}

func (ChangeActionNop) ObjectPath() string { return "" }

func (ChangeActionNop) Do(ctx context.Context, mountPoint string) error { return nil }

type ChangeActionCreateFile struct {
	Path string
	Size clext_modl.DataSize
}

var _ ChangeAction = ChangeActionCreateFile{}

func (ChangeActionCreateFile) isChangeAction() {}

func (c ChangeActionCreateFile) ObjectPath() string { return c.Path }

func (c ChangeActionCreateFile) Do(ctx context.Context, mountPoint string) error {
	p := filepath.Join(mountPoint, c.Path)

	f, err := osutil.OpenFileSize(ctx, p, c.Size.Amount(), true)
	if err != nil {
		return err
	}

	return f.Close()
}

type ChangeActionRemove struct {
	Path string
}

var _ ChangeAction = ChangeActionRemove{}

func (ChangeActionRemove) isChangeAction() {}

func (c ChangeActionRemove) ObjectPath() string { return c.Path }

func (c ChangeActionRemove) Do(ctx context.Context, mountPoint string) error {
	err := os.Remove(filepath.Join(mountPoint, c.Path))
	if os.IsNotExist(err) {
		return nil
	}

	return err
}
