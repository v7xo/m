package model

import (
	"fmt"
	"slices"

	"gopkg.in/yaml.v3"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type Replication struct {
	Spec       SnapshotSpec `yaml:"spec"`
	IsDisabled bool         `yaml:"is_disabled"`
}

func (v Replication) ToDomain(nameID objectid.ID) (res model.Replication, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to map file storage model '%s' to domain model '%s'; %w", typestring.TypeStringForExpr(v), typestring.TypeStringForExpr(res), err)
		}
	}()

	res.NameID = nameID
	res.IsDisabled = v.IsDisabled

	if res.Spec, err = v.Spec.ToDomain(); err != nil {
		return model.Replication{}, err
	}

	return res, nil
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

func (v ReplicationSet) ToDomain() (model.ReplicationList, error) {
	if v == nil {
		return nil, nil
	}

	res := make(model.ReplicationList, len(v))
	i := 0

	for n, r := range v {
		var err error

		if res[i], err = r.ToDomain(n); err != nil {
			return nil, fmt.Errorf("error occurred at '%s' item of '%s'; %w", n, typestring.TypeStringForExpr(v), err)
		}

		i++
	}

	slices.SortFunc(res, func(a, b model.Replication) int { return a.NameID.CompareTo(b.NameID) })

	return res, nil
}
