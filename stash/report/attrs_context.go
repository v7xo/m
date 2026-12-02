package report

import (
	"context"
	"maps"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
)

type attrsContextBuilder struct {
	dict                attrname.Dict
	addReportDetailTags Tag
}

func (v *attrsContextBuilder) Obj(n attrname.Name, val ObjectAttrs) *attrsContextBuilder {
	v.dict[n] = val

	return v
}

func (v *attrsContextBuilder) AddReportDetailTags(val Tag) *attrsContextBuilder {
	v.addReportDetailTags = val

	return v
}

func (v *attrsContextBuilder) Context(ctx context.Context) context.Context {
	if len(v.dict) == 0 && v.addReportDetailTags == 0 {
		return ctx
	}

	var tags Tag

	if ok, _ := tags.FromContext(ctx); ok {
		tags |= v.addReportDetailTags
	} else {
		tags = v.addReportDetailTags
	}

	dict := maps.Clone(v.dict)
	dict[attrname.ReportDetailTags] = tags

	return attrname.DictContext(ctx, dict)
}

func NewAttrsContext() *attrsContextBuilder {
	return &attrsContextBuilder{dict: make(attrname.Dict, 11)} // nolint
}
