package compiler

import (
	"embed"
	"github.com/dop251/goja"
)

var (
	compiledLibs []*goja.Program

	//go:embed lib/core.min.js lib/promisify.js lib/regenerator.js lib/babel-shim.js
	embeddedLibs embed.FS
)

// Initialize and compile our embeddedLibs from packr's box
func init() {
	libs, err := embeddedLibs.ReadDir("lib")

	if err != nil {
		panic(err)
	}

	compiledLibs = make([]*goja.Program, len(libs))

	for i, lib := range libs {
		b, err := embeddedLibs.ReadFile("lib/" + lib.Name())

		if err != nil {
			panic(err)
		}

		compiledLibs[i] = goja.MustCompile(
			lib.Name(),
			string(b),
			true,
		)
	}
}

// RunLibraries executes our precompiled libraries in this VM
func RunLibraries(vm *goja.Runtime) (err error) {
	for _, lib := range compiledLibs {
		_, err = vm.RunProgram(lib)

		if err != nil {
			return
		}
	}

	return
}
