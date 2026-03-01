package esbuild_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestEsbuild(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Esbuild Suite")
}
