package esbuild

import (
	"errors"
	"github.com/evanw/esbuild/pkg/api"
)

func NewTransformer() *Transformer {
	return &Transformer{}
}

type Transformer struct {
}

func (c *Transformer) Transform(src, filename string) (string, error) {
	res := api.Transform(src, api.TransformOptions{
		Target:     api.ES2015,
		Format:     api.FormatCommonJS,
		Sourcefile: filename,
	})

	if len(res.Errors) > 0 {
		return "", errors.New(res.Errors[0].Text)
	}

	return string(res.Code), nil
}
