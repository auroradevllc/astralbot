package plugins

import (
	"github.com/auroradevllc/astralbot/plugins/compiler"
	"github.com/auroradevllc/astralbot/plugins/eventloop"
	_ "github.com/auroradevllc/astralbot/plugins/modules/bot"
	"github.com/auroradevllc/astralbot/plugins/modules/require"
	_ "github.com/auroradevllc/astralbot/plugins/modules/sys"
	"github.com/auroradevllc/astralbot/plugins/modules/sys/buffer"
	"github.com/auroradevllc/astralbot/plugins/modules/sys/console"
	"github.com/dop251/goja"
	"github.com/spf13/afero"
)

// Create a new VM, load corejs, and register an event loop/registry
// fs is a limited, base path fs of the plugin.
func (l *Loader) newVm(fs afero.Fs) (*eventloop.EventLoop, error) {
	vm := goja.New()

	vm.SetFieldNameMapper(goja.TagFieldNameMapper("json", true))

	if err := compiler.RunLibraries(vm); err != nil {
		return nil, err
	}

	loop := eventloop.NewEventLoop(vm)

	reg := require.NewRegistry(require.WithLoader(moduleLoader(fs)), require.WithContainer(l.container))

	rrt := reg.Enable(vm, loop)

	// Override FS with our FS
	rrt.Container().Decorate(func() afero.Fs {
		return fs
	})

	vm.Set("console", console.Loader(vm))
	vm.Set("Buffer", buffer.Loader(vm))

	return loop, nil
}
