package plugins

import (
	"errors"
	"os"
	"syscall"

	"github.com/auroradevllc/astralbot/plugins/modules/require"
	"github.com/spf13/afero"
)

// Create a module laoder from the specified filesystem.
// fs should be a BasePathFS to use pwd ""
func moduleLoader(fs afero.Fs) require.SourceLoader {
	return func(filename string) ([]byte, error) {
		data, err := afero.ReadFile(fs, filename)
		if err != nil {
			if os.IsNotExist(err) || errors.Is(err, syscall.EISDIR) {
				err = require.ModuleFileDoesNotExistError
			}
		}
		return data, err
	}
}
