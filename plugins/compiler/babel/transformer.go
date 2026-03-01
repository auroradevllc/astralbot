package babel

import (
	_ "embed"
	"sync"
	"time"

	"github.com/dop251/goja"
	"github.com/mitchellh/mapstructure"
	log "github.com/sirupsen/logrus"
)

var (
	DefaultOpts = map[string]interface{}{
		"presets": []interface{}{
			[]interface{}{"env", map[string]interface{}{"targets": "defaults,ie 11"}},
		},
		"plugins": []string{
			"proposal-async-generator-functions",
			"transform-async-to-generator",
		},
		"ast":           false,
		"sourceMaps":    false,
		"babelrc":       false,
		"compact":       false,
		"retainLines":   true,
		"highlightCode": false,
	}

	once        sync.Once // nolint:gochecknoglobals
	globalBabel *babel    // nolint:gochecknoglobals
)

func NewTransformer() *Transformer {
	return &Transformer{}
}

type Transformer struct{}

// Transform the given code into ES5
func (c *Transformer) Transform(src, filename string) (code string, err error) {
	var b *babel
	if b, err = newBabel(); err != nil {
		return
	}

	return b.Transform(src, filename)
}

type babel struct {
	vm        *goja.Runtime
	this      goja.Value
	transform goja.Callable
	mutex     sync.Mutex //TODO: cache goja.CompileAST() in an init() function?
}

//go:embed babel.min.js
var babelSrc string

func newBabel() (*babel, error) {
	var err error

	once.Do(func() {
		vm := goja.New()

		if _, err = vm.RunString(babelSrc); err != nil {
			panic(err)
		}

		this := vm.Get("Babel")
		bObj := this.ToObject(vm)
		globalBabel = &babel{vm: vm, this: this}
		if err = vm.ExportTo(bObj.Get("transform"), &globalBabel.transform); err != nil {
			return
		}
	})

	return globalBabel, err
}

// Transform the given code into ES5, while synchronizing to ensure only a single
// bundle instance / Goja VM is in use at a time.
func (b *babel) Transform(src, filename string) (string, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	opts := make(map[string]interface{})
	for k, v := range DefaultOpts {
		opts[k] = v
	}
	opts["filename"] = filename

	log.WithFields(log.Fields{
		"options": opts,
	}).Debug("Transforming source with babel")

	startTime := time.Now()
	v, err := b.transform(b.this, b.vm.ToValue(src), b.vm.ToValue(opts))
	if err != nil {
		return "", err
	}
	log.WithFields(log.Fields{
		"time": time.Since(startTime),
		"file": filename,
	}).Debug("Babel transformation complete")

	vO := v.ToObject(b.vm)
	var code string
	if err = b.vm.ExportTo(vO.Get("code"), &code); err != nil {
		return code, err
	}
	var rawMap map[string]interface{}
	if err = b.vm.ExportTo(vO.Get("map"), &rawMap); err != nil {
		return code, err
	}
	var srcMap SourceMap
	if err = mapstructure.Decode(rawMap, &srcMap); err != nil {
		log.WithFields(log.Fields{
			"time": time.Since(startTime),
			"file": filename,
		}).Warn("Could not decode source map")

		return code, err
	}

	log.WithFields(log.Fields{
		"time": time.Since(startTime),
		"file": filename,
	}).Debug("Successfully compiled file")

	return code, err
}
