package build_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/foomo/gotsrpc/v3/config"
	"github.com/foomo/gotsrpc/v3/internal/build"
)

func TestBuildRegeneratesAfterRemovingGeneratedFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
	}
	write("go.mod", "module example.com/tmp\n\ngo 1.21\n")
	write("client.ts", "")
	write("service.go", "package tmp\n\ntype Service struct{}\n\nfunc (s *Service) Hello(name string) string { return name }\n")

	conf := &config.Config{
		Module: config.Namespace{Name: "example.com/tmp", Path: dir},
		Targets: map[string]*config.Target{
			"tmp": {
				Package:  "example.com/tmp",
				Services: map[string]string{"/service": "Service"},
				Out:      filepath.Join(dir, "client.ts"),
				TSRPC:    []string{"Service"},
			},
		},
	}

	// a stale generated file that no longer parses must not survive into the load
	stale := filepath.Join(dir, "gotsrpc_gen.go")

	write("gotsrpc_gen.go", "package tmp\n\nthis is not go\n")

	require.NoError(t, build.Build(conf, t.TempDir(), t.TempDir()))

	generated, err := os.ReadFile(stale)
	require.NoError(t, err)
	assert.Contains(t, string(generated), "ServiceGoTSRPCProxy")
	assert.FileExists(t, filepath.Join(dir, "client.ts"))
}
