package fs

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"rn.m.vo7.io/vo7io/m/gocl/misc/etag"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/pagination"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/storage"
	storage_model "rn.m.vo7.io/vo7io/m/stash/storage/fs/model"
)

type (
	e interface {
		SetNameID(n objectid.ID) error
		SetETag(etag.ETag) error
	}
	d       interface{ Validate() error }
	ed[T d] interface {
		e
		ToDomain() (T, error)
	}

	impl struct {
		fopt.LogOpt
		fs     fs.FS
		fsName string

		planDirRel            string
		exportedStorageDirRel string
	}
)

func (s *impl) PlanList(ctx context.Context, filt model.EntityFilter, pag *pagination.Params) (model.PlanList, error) {
	return s.loadList[
		model.PlanList,
		storage_model.Plan,
		model.Plan,
		*storage_model.Plan](ctx, filt, pag, s.planDirRel, FileBaseNameSuffixPlan)
}

func (s *impl) ExportedStorageList(ctx context.Context, filt model.EntityFilter, pag *pagination.Params) (model.ExportedStorageList, error) {
	return s.loadList[
		model.ExportedStorageList,
		storage_model.ExportedStorage,
		model.ExportedStorage,
		*storage_model.ExportedStorage](ctx, filt, pag, s.exportedStorageDirRel, FileBaseNameSuffixExportedStorage)
}

func (s *impl) loadList[
	S ~[]ED,
	E any,
	ED d,
	C interface {
		ed[ED]
		*E
	}](
	ctx context.Context,
	filt model.EntityFilter,
	pag *pagination.Params,
	dirRel string,
	fileNameSuffix string,
) (res S, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to load list of '%s' (file storage '%s'); %w", typestring.TypeStringFor[E](), s.fsName, err)

			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().Trace(ctx).Msgf("completed to load list of '%s' (file storage '%s'); '%d' items loaded", typestring.TypeStringFor[E](), s.fsName, len(res))
	}()

	if pag != nil && pag.Size == 0 {
		return nil, nil
	} else if pag != nil {
		return nil, fmt.Errorf("%w; pagination not supported", errs.ErrNotSupported)
	}

	dir, err := s.fs.Open(dirRel)
	if os.IsNotExist(err) {
		s.Log().Warn(ctx).Err(err).Msgf("path '%s' (in '%s') not exists, that's why list is empty", dirRel, s.fsName)

		return nil, nil
	} else if err != nil {
		return nil, err
	}

	defer dir.Close()

	dirTyped, ok := dir.(fs.ReadDirFile)
	if !ok {
		return nil, fmt.Errorf("specified plan directory relative path '%s' not represents a directory", dirRel)
	}

	suffixes := []string{
		fileNameSuffix + YAMLFileExtension,
		fileNameSuffix + YMLFileExtension,
	}

	entries, readDirErr := dirTyped.ReadDir(0)
	if readDirErr != nil {
		return nil, fmt.Errorf("failed to read directory '%s'; %w", dirRel, readDirErr)
	}

	s.Log().Trace(ctx).Msgf("directory '%s' (in '%s') contains '%d' entries", dirRel, s.fsName, len(entries))

	var filtNames map[string]struct{}

	if filt.Name != nil && *filt.Name != nil {
		filtNames = make(map[string]struct{}, len(*filt.Name))

		for j := range len(*filt.Name) {
			filtNames[(*filt.Name)[j].AsString()] = struct{}{}
		}
	}

	type listElem struct {
		e ED
		n string
	}

	etagCalcBuf := make([]byte, 0, 4096) // nolint:mnd,revive
	list := []listElem{}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		var (
			entityName string
			ok         bool
		)

		for j := 0; j < len(suffixes) && !ok; j++ {
			entityName, ok = strings.CutSuffix(entry.Name(), suffixes[j])
		}

		if !ok {
			continue
		}

		if _, ok := filtNames[entityName]; filtNames != nil && !ok {
			continue
		}

		fName := filepath.Join(dirRel, entry.Name())
		failMsgPrologue := fmt.Sprintf("failed to load '%s' from file '%s' (in '%s')", typestring.TypeStringFor[E](), fName, s.fsName)

		f, openErr := s.fs.Open(fName)
		if openErr != nil {
			s.Log().Err(ctx, fmt.Errorf("%s; failed to open file; %w", failMsgPrologue, openErr)).Send()

			continue
		}

		s.Log().Trace(ctx).Msgf("succeeded to open file '%s' (in '%s')", fName, s.fsName)

		var loadedEntity C = new(E)

		loadErr := s.loadEntityYAMLFile[E, C](f, entityName, etagCalcBuf, loadedEntity)
		if loadErr != nil {
			s.Log().Err(ctx, fmt.Errorf("%s; %w", failMsgPrologue, loadErr)).Send()
			f.Close()

			continue
		}

		s.Log().Trace(ctx).Msgf("succeeded to load '%s' from file '%s' (in '%s')", typestring.TypeStringFor[E](), fName, s.fsName)
		f.Close() // nolint:errcheck

		domainEntity, domainErr := loadedEntity.ToDomain()
		if domainErr != nil {
			s.Log().Err(ctx, fmt.Errorf("%s; %w", failMsgPrologue, domainErr)).Send()

			continue
		}

		if validateErr := domainEntity.Validate(); validateErr != nil {
			s.Log().Err(ctx, fmt.Errorf("%s; %w", failMsgPrologue, validateErr)).Send()

			continue
		}

		s.Log().Trace(ctx).Msgf("succeeded to validate '%s' from file '%s' (in '%s')", typestring.TypeStringFor[ED](), fName, s.fsName)

		list = append(list, listElem{n: entityName, e: domainEntity})
	}

	slices.SortFunc(list, func(a, b listElem) int { return strings.Compare(a.n, b.n) })

	res = make(S, len(list))

	for i := range len(list) {
		res[i] = list[i].e
	}

	return res, nil
}

func (s *impl) loadEntityYAMLFile[
	E any,
	C interface {
		e
		*E
	}](r io.Reader, name string, etagCalcBuf []byte, dst C) error {
	nameID, err := objectid.Parse(name)
	if err != nil {
		return fmt.Errorf("failed to parse name '%s' as name ID; %w", name, err)
	}

	dec := s.createYAMLDecoder(r)

	if err = dec.Decode(&dst); err != nil {
		return fmt.Errorf("failed to decode YAML of '%s' into entity of type '%s'; %w", name, typestring.TypeStringFor[E](), err)
	}

	if err = dst.SetNameID(nameID); err != nil {
		return fmt.Errorf("failed to set name ID for entity of type '%s'; %w", typestring.TypeStringFor[E](), err)
	}

	etag, err := s.calculateETag(etagCalcBuf, dst)
	if err != nil {
		return fmt.Errorf("failed to calculate ETag for '%s'; %w", name, err)
	}

	if err = dst.SetETag(etag); err != nil {
		return fmt.Errorf("failed to set ETag for entity of type '%s'; %w", typestring.TypeStringFor[E](), err)
	}

	return nil
}

func (*impl) calculateETag[T any](buf []byte, p *T) (etag.ETag, error) {
	bbuf := bytes.NewBuffer(buf)
	enc := yaml.NewEncoder(bbuf)

	enc.SetIndent(1)

	if err := enc.Encode(p); err != nil {
		return nil, err
	}

	h := sha256.Sum256(bbuf.Bytes())

	return h[:], nil
}

func (*impl) createYAMLDecoder(r io.Reader) *yaml.Decoder {
	res := yaml.NewDecoder(r)

	res.KnownFields(false)

	return res
}

func New(opts ...OptionFn) (res storage.Storage, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[impl](), err)
		}
	}()

	impl := &impl{
		planDirRel:            DefaultDirRelPlan,
		exportedStorageDirRel: DefaultDirRelExportedStorage,
	}

	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	if impl.fs == nil {
		return nil, errors.New("no file system specified")
	}

	if impl.planDirRel == "" {
		return nil, errors.New("no relative path for plans specified")
	}

	if impl.exportedStorageDirRel == "" {
		return nil, errors.New("no relative path for exported storages specified")
	}

	if impl.fsName == "" {
		impl.fsName = placeholder.Unknown
	}

	return impl, nil
}
