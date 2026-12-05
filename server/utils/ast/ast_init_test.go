package ast

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// The legacy injection/rollback cases write their target files. Run them in an
// isolated fixture tree so test execution cannot edit or break the working copy.
func TestMain(m *testing.M) {
	code := func() int {
		root, err := os.MkdirTemp("", "gva-ast-fixtures-")
		if err != nil {
			panic(err)
		}
		defer os.RemoveAll(root)
		source, err := filepath.Abs("../..")
		if err != nil {
			panic(err)
		}
		for _, dir := range []string{"api", "router", "service", "initialize", "plugin"} {
			if err := os.CopyFS(filepath.Join(root, "server", dir), os.DirFS(filepath.Join(source, dir))); err != nil {
				panic(err)
			}
		}
		if err := os.CopyFS(filepath.Join(root, "server/plugin/gva"), os.DirFS(filepath.Join(source, "plugin/announcement"))); err != nil {
			panic(err)
		}
		// AST cases use a generic plugin's historical generator entrypoint.
		data, err := os.ReadFile(filepath.Join(source, "plugin/announcement/gen/gen.go"))
		if err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(root, "server/plugin/gva/gen/main.go"), data, 0600); err != nil {
			panic(err)
		}
		global.GVA_CONFIG.AutoCode.Root = root
		global.GVA_CONFIG.AutoCode.Server = "server"
		fmt.Println("AST fixtures isolated in temporary workspace")
		return m.Run()
	}()
	os.Exit(code)
}
