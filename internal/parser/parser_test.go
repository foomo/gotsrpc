package parser_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/foomo/gotsrpc/v3/config"
	"github.com/foomo/gotsrpc/v3/internal/parser"
)

func moduleNamespace(t *testing.T) config.Namespace {
	t.Helper()

	root, err := filepath.Abs("../..")
	require.NoError(t, err)

	return config.Namespace{Name: "github.com/foomo/gotsrpc/v3", Path: root}
}

func TestParsePackageMemoizes(t *testing.T) {
	gomod := moduleNamespace(t)

	const packageName = "github.com/foomo/gotsrpc/v3/tests/common"

	t.Cleanup(func() { parser.Forget(gomod, packageName) })

	first, err := parser.ParsePackage(gomod, packageName)
	require.NoError(t, err)

	second, err := parser.ParsePackage(gomod, packageName)
	require.NoError(t, err)
	assert.Same(t, first, second)

	parser.Forget(gomod, packageName)
	assert.False(t, parser.IsLoaded(gomod, packageName))

	third, err := parser.ParsePackage(gomod, packageName)
	require.NoError(t, err)
	assert.NotSame(t, first, third)
}

func TestParsePackageDoesNotMemoizeErrors(t *testing.T) {
	gomod := moduleNamespace(t)

	const packageName = "github.com/foomo/gotsrpc/v3/does/not/exist"

	_, err := parser.ParsePackage(gomod, packageName)
	require.Error(t, err)
	assert.False(t, parser.IsLoaded(gomod, packageName))
}
