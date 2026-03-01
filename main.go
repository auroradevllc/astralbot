package main

import (
	"github.com/auroradevllc/astral/v3"
	"github.com/auroradevllc/astralbot/config"
	"github.com/auroradevllc/astralbot/plugins"
	"github.com/auroradevllc/astralbot/utils/digext"
	"github.com/spf13/afero"
)

func main() {
	a := astral.New()

	c := digext.New()

	fs := afero.NewMemMapFs()
	cfg := &config.ViperProvider{}

	c.Provides(func() (*astral.Route, afero.Fs, config.Provider) {
		return a, fs, cfg
	})

	loader := plugins.New(cfg, fs, c)
	loader.Register()
}
