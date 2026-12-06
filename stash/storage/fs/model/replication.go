package model

import (
	"fmt"
	"slices"

	"gopkg.in/yaml.v3"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type Replication struct {
	Spec       SnapshotSpec `yaml:"spec"`
	IsDisabled bool         `yaml:"is_disabled"`
}

func (v *Replication) FromDomain(in model.Replication) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	cp := Replication{
		IsDisabled: in.IsDisabled,
	}

	if err = cp.Spec.FromDomain(in.Spec); err != nil {
		return err
	}

	*v = cp

	return nil
}

func (v Replication) Domain(nameID objectid.ID) (out model.Replication, err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(out, v, err)
		}
	}()

	out.NameID = nameID
	out.IsDisabled = v.IsDisabled

	if out.Spec, err = v.Spec.Domain(); err != nil {
		return model.Replication{}, err
	}

	return out, nil
}

type ReplicationSet map[objectid.ID]Replication

func (v ReplicationSet) MarshalYAML() (any, error) {
	if v == nil {
		return nil, nil
	} else if len(v) == 0 {
		return map[objectid.ID]Replication(v), nil
	}

	keys := make([]objectid.ID, 0, len(v))

	for key := range v {
		keys = append(keys, key)
	}

	slices.SortFunc(keys, func(a, b objectid.ID) int { return a.CompareTo(b) })

	res := &yaml.Node{
		Kind: yaml.MappingNode,
		Tag:  "!!map",
	}

	for _, key := range keys {
		var keyNode yaml.Node

		if err := keyNode.Encode(key); err != nil {
			return nil, err
		}

		var valNode yaml.Node

		if err := valNode.Encode(v[key]); err != nil {
			return nil, err
		}

		res.Content = append(res.Content, &keyNode, &valNode)
	}

	return res, nil
}

func (v *ReplicationSet) FromDomain(in model.ReplicationList) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	if in == nil {
		*v = nil

		return nil
	}

	cp := make(ReplicationSet, len(in))

	for i, r := range in {
		if _, ok := cp[r.NameID]; ok {
			return fmt.Errorf("duplicated replication name '%s' occurred at '%d' position", r.NameID, i)
		}

		var t Replication

		if err = t.FromDomain(r); err != nil {
			return err
		}

		cp[in[i].NameID] = t
	}

	*v = cp

	return nil
}

func (v ReplicationSet) Domain() (model.ReplicationList, error) {
	if v == nil {
		return nil, nil
	}

	res := make(model.ReplicationList, len(v))
	i := 0

	for n, r := range v {
		var err error

		if res[i], err = r.Domain(n); err != nil {
			return nil, fmt.Errorf("error occurred at '%s' item of '%s'; %w", n, typestring.TypeStringForExpr(v), err)
		}

		i++
	}

	slices.SortFunc(res, func(a, b model.Replication) int { return a.NameID.CompareTo(b.NameID) })

	return res, nil
}
