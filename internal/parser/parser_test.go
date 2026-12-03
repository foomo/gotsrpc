package parser

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/foomo/gotsrpc/v3/config"
)

func TestParsePackageMemoizes(t *testing.T) {
	root, err := filepath.Abs("../..")
	require.NoError(t, err)

	gomod := config.Namespace{Name: "github.com/foomo/gotsrpc/v3", Path: root}
	const packageName = "github.com/foomo/gotsrpc/v3/tests/common"

	t.Cleanup(func() { Forget(gomod, packageName) })

	first, err := parsePackage(nil, gomod, packageName)
	require.NoError(t, err)

	second, err := parsePackage(nil, gomod, packageName)
	require.NoError(t, err)
	assert.Same(t, first, second)

	Forget(gomod, packageName)

	third, err := parsePackage(nil, gomod, packageName)
	require.NoError(t, err)
	assert.NotSame(t, first, third)
}

func TestParsePackageDoesNotMemoizeErrors(t *testing.T) {
	root, err := filepath.Abs("../..")
	require.NoError(t, err)

	gomod := config.Namespace{Name: "github.com/foomo/gotsrpc/v3", Path: root}
	const packageName = "github.com/foomo/gotsrpc/v3/does/not/exist"

	_, err = parsePackage(nil, gomod, packageName)
	require.Error(t, err)
	assert.NotContains(t, loadedPackages, gomod.Path+"\x00"+packageName)
}
