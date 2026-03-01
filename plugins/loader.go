package plugins

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/auroradevllc/astralbot/config"
	"github.com/auroradevllc/astralbot/plugins/compiler"
	"github.com/auroradevllc/astralbot/utils/digext"
	"github.com/dop251/goja"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/afero"
	"github.com/spf13/afero/tarfs"
	"github.com/spf13/afero/zipfs"

	"os"
	"path"
	"sync"
)

type pluginType int

const (
	invalidPlugin pluginType = iota
	jsPlugin
	dirPlugin
	zipPlugin
	tarPlugin
	tarGzippedPlugin
)

var (
	errUnsupportedArchive = errors.New("unsupported archive type")
	errPluginNoFile       = errors.New("no plugin.js exists")
)

type Loader struct {
	config    config.Provider
	fs        afero.Fs
	c         *compiler.Compiler
	container digext.DependencyContainer
}

func New(config config.Provider, fs afero.Fs, container digext.DependencyContainer) *Loader {
	return &Loader{
		fs:        fs,
		c:         compiler.New(config.GetString("services.plugins.transformer")),
		container: container,
	}
}

// Register loads plugins from the specified filesystem under "plugins"
func (l *Loader) Register() {
	log.Info("Loading plugins")

	pluginFolders, err := afero.ReadDir(l.fs, "plugins")

	if err != nil {
		log.WithError(err).Error("Unable to scan plugin directory")
		return
	}

	wg := &sync.WaitGroup{}

	for _, f := range pluginFolders {
		t := validPluginFile(f)

		if t == invalidPlugin {
			continue
		}

		wg.Add(1)

		go l.load(wg, t, path.Join("plugins", f.Name()))
	}

	wg.Wait()
}

// Loads the plugin specifically in a new goroutine
// This lets us load many plugins at once, depending only on babel being single-use at a time.
func (l *Loader) load(w *sync.WaitGroup, t pluginType, pluginPath string) {
	var err error

	switch t {
	case jsPlugin:
		err = l.loadJsPlugin(l.fs, pluginPath)
	case dirPlugin:
		err = l.loadDirectoryPlugin(l.fs, pluginPath)
	case zipPlugin:
	case tarPlugin:
	case tarGzippedPlugin:
		err = l.loadArchivePlugin(t, pluginPath)
	}

	if err != nil {
		log.WithFields(log.Fields{
			"error": err,
			"path":  pluginPath,
		}).Warn("Unable to load plugin")
	} else {
		log.WithField("plugin", pluginPath).Debug("Loaded plugin")
	}

	w.Done()
}

// Load a plugin from a directory.
// This is the simplest method of loading, and will allow plugins to exist on the filesystem.
func (l *Loader) loadJsPlugin(fs afero.Fs, pluginPath string) error {
	log.WithFields(log.Fields{
		"path": pluginPath,
	}).Info("Loading plugin")

	fileName := path.Base(pluginPath)

	ext := path.Ext(fileName)

	meta := Meta{
		Name: fileName[0 : len(fileName)-len(ext)],
		Main: pluginPath,
	}

	return l.loadPlugin(fs, meta, pluginPath)
}

// Load a plugin from a directory.
// This is the simplest method of loading, and will allow plugins to exist on the filesystem.
func (l *Loader) loadDirectoryPlugin(fs afero.Fs, pluginPath string) error {
	if pluginPath != "" {
		fs = afero.NewBasePathFs(fs, pluginPath)
	}

	meta := Meta{}

	f, err := fs.Open("plugin.json")

	if err != nil {
		return err
	}

	defer f.Close()

	if err = json.NewDecoder(f).Decode(&meta); err != nil {
		return err
	}

	pluginFilePath := ""

	if meta.Main != "" {
		pluginFilePath = meta.Main
	} else {
		for _, fileName := range []string{"plugin.js", "plugin.ts"} {
			if _, err := fs.Stat(fileName); !os.IsNotExist(err) {
				pluginFilePath = fileName
				break
			}
		}
	}

	if pluginFilePath == "" {
		return errPluginNoFile
	}

	log.WithFields(log.Fields{
		"path": pluginPath,
	}).Info("Loading plugin")

	return l.loadPlugin(fs, meta, pluginFilePath)
}

// Load a plugin from a zip/tar file
func (l *Loader) loadArchivePlugin(t pluginType, pluginPath string) error {
	stat, err := l.fs.Stat(pluginPath)

	if err != nil {
		return err
	}

	f, err := l.fs.Open(pluginPath)

	if err != nil {
		return err
	}

	var newFs afero.Fs

	switch t {
	case zipPlugin:
		z, err := zip.NewReader(f, stat.Size())

		if err != nil {
			return err
		}

		newFs = zipfs.New(z)
	case tarPlugin:
		newFs = tarfs.New(tar.NewReader(f))
	case tarGzippedPlugin:
		gz, err := gzip.NewReader(f)

		if err != nil {
			return err
		}

		newFs = tarfs.New(tar.NewReader(gz))
	}

	if newFs != nil {
		return l.loadDirectoryPlugin(newFs, "")
	}

	return errUnsupportedArchive
}

// Do the actual loading of the plugin from the fs using file
func (l *Loader) loadPlugin(fs afero.Fs, meta Meta, file string) error {
	f, err := fs.Open(file)

	if err != nil {
		return err
	}

	defer f.Close()

	b, err := io.ReadAll(f)

	if err != nil {
		return err
	}

	prg, _, err := l.c.Compile(string(b), path.Base(file), "", "", false, compiler.CompatibilityModeExtended)

	if err != nil {
		return fmt.Errorf("compilation error for %s: %w", file, err)
	}

	// pluginFs is a copy-on-write filesystem backed by the plugin base, as well as a local directory
	// Local directory will be (baseFs) "pluginData/" + pluginName

	pluginDataPath := path.Join("pluginData", meta.Name)

	if _, err := l.fs.Stat(pluginDataPath); os.IsNotExist(err) {
		err = fs.MkdirAll(pluginDataPath, 0755)

		if err != nil {
			return err
		}
	}

	pluginFs := afero.NewBasePathFs(l.fs, pluginDataPath)

	loop, err := l.newVm(afero.NewCopyOnWriteFs(fs, pluginFs))

	if err != nil {
		return err
	}

	log.WithField("plugin", file).Debug("Starting event loop")

	// Start event loop
	loop.Start()

	// Run code on event loop
	loop.RunOnLoop(func(rt *goja.Runtime) {
		log.WithField("plugin", file).Debug("Event loop starting plugin")

		_, err = rt.RunProgram(prg)

		if err != nil {
			log.WithFields(log.Fields{
				"error":  err,
				"plugin": file,
			}).Fatal("Error running compiled plugin!")
		} else {
			log.WithField("plugin", file).Debug("Finished executing plugin startup")
		}
	})

	return err
}

// Validate plugin file/type
func validPluginFile(f os.FileInfo) pluginType {
	if f.Name()[0] == '.' {
		return invalidPlugin
	}

	if f.IsDir() {
		return dirPlugin
	}

	ext := path.Ext(f.Name())

	switch ext {
	case ".js":
		return jsPlugin
	case ".zip":
		return zipPlugin
	case ".tar":
		return tarPlugin
	case ".tar.gz":
		return tarGzippedPlugin
	}

	return invalidPlugin
}
