/*
 *
 * k6 - a next-generation load testing tool
 * Copyright (C) 2017 Load Impact
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>.
 *
 */

package compiler

import (
	"github.com/auroradevllc/astralbot/plugins/compiler/babel"
	"github.com/auroradevllc/astralbot/plugins/compiler/esbuild"
	"github.com/dop251/goja"
	"github.com/dop251/goja/parser"
)

// CompatibilityMode specifies the JS compatibility mode
// nolint:lll
type CompatibilityMode uint8

const (
	// CompatibilityModeExtended achieves ES6+ compatibility with Babel and core.js
	CompatibilityModeExtended CompatibilityMode = iota + 1
	// CompatibilityModeBase is standard goja ES5.1+
	CompatibilityModeBase
)

type Transformer interface {
	Transform(src, filename string) (code string, err error)
}

// A Compiler compiles JavaScript source code (ES5.1 or ES6) into a goja.Program
type Compiler struct {
	transformer Transformer
}

// New returns a new Compiler
func New(transformerName string) *Compiler {
	var transformer Transformer

	switch transformerName {
	case "esbuild":
		transformer = esbuild.NewTransformer()
	case "babel":
		fallthrough
	default:
		transformer = babel.NewTransformer()
	}

	return &Compiler{
		transformer: transformer,
	}
}

// Compile the program in the given CompatibilityMode, optionally running pre and post code.
func (c *Compiler) Compile(src, filename, pre, post string,
	strict bool, compatMode CompatibilityMode) (*goja.Program, string, error) {
	code := pre + src + post
	ast, err := parser.ParseFile(nil, filename, code, 0)
	if err != nil {
		if compatMode == CompatibilityModeExtended {
			code, err = c.transformer.Transform(src, filename)

			if err != nil {
				return nil, code, err
			}

			ast, err := parser.ParseFile(nil, filename, code, 0)

			if err != nil {
				return nil, code, err
			}

			pgm, err := goja.CompileAST(ast, strict)

			return pgm, code, err
		}
		return nil, code, err
	}
	pgm, err := goja.CompileAST(ast, strict)
	return pgm, code, err
}
