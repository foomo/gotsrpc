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
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
	}
	write("go.mod", "module example.com/tmp\n\ngo 1.21\n")
	write("client.ts", "")
	write("service.go", "package tmp\n\ntype Thing struct{ Name string }\n\ntype Service struct{}\n\nfunc (s *Service) Hello(name string) string { return name }\n")
	// dep's service uses tmp.Thing, so target "a" loads example.com/tmp
	// while the stale generated file below is still on disk
	write("dep/service.go", "package dep\n\nimport \"example.com/tmp\"\n\ntype Service struct{}\n\nfunc (s *Service) Get() tmp.Thing { return tmp.Thing{} }\n")

	conf := &config.Config{
		Module: config.Namespace{Name: "example.com/tmp", Path: dir},
		Targets: map[string]*config.Target{
			// targets build in name order: "a" runs before "b"
			"a": {
				Package:  "example.com/tmp/dep",
				Services: map[string]string{"/dep": "Service"},
			},
			"b": {
				Package:  "example.com/tmp",
				Services: map[string]string{"/service": "Service"},
				Out:      filepath.Join(dir, "client.ts"),
				TSRPC:    []string{"Service"},
			},
		},
	}

	// a stale generated file must not survive into the load of its own target,
	// even when an earlier target already loaded the package with it present
	stale := filepath.Join(dir, "gotsrpc_gen.go")

	write("gotsrpc_gen.go", "package tmp\n\nfunc (s *Service) Stale() string { return \"\" }\n")

	require.NoError(t, build.Build(conf, t.TempDir(), t.TempDir()))

	generated, err := os.ReadFile(stale)
	require.NoError(t, err)
	assert.Contains(t, string(generated), "ServiceGoTSRPCProxy")
	assert.NotContains(t, string(generated), "Stale")
	assert.FileExists(t, filepath.Join(dir, "client.ts"))
}
