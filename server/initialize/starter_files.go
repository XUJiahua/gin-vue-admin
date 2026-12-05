package initialize

import (
	"github.com/gin-gonic/gin"
	"io/fs"
	"net/http"
	"os"
	"strings"
)

// registerStarterFiles preserves the legacy URL shape, behind the Engine admin
// gate. Rooted FS rejects symlink escapes; directory listing is always disabled.
func registerStarterFiles(engine *gin.Engine, directory string) {
	route := "/" + strings.Trim(directory, "/")
	engine.GET(route+"/*filepath", func(c *gin.Context) {
		root, err := os.OpenRoot(directory)
		if err != nil {
			c.Status(404)
			return
		}
		defer root.Close()
		name := strings.TrimPrefix(c.Param("filepath"), "/")
		if !fs.ValidPath(name) || name == "." {
			c.Status(404)
			return
		}
		file, err := root.Open(name)
		if err != nil {
			c.Status(404)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			c.Status(404)
			return
		}
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Cache-Control", "no-store")
		// Admin-authenticated attachments are downloads, not active HTML/SVG on the app origin.
		c.Header("Content-Disposition", `attachment`)
		c.Header("Content-Type", "application/octet-stream")
		http.ServeContent(c.Writer, c.Request, info.Name(), info.ModTime(), file)
	})
}
