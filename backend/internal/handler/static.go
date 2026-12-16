package handler

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shin31500929/Memoria/backend/internal/response"
)

// SPA はビルド済みフロントエンドを配信する。存在しないパスはindex.htmlを返し、
// クライアント側のルーティング（/albums など）に任せる。/api 配下はJSONの404を返す。
func SPA(dir string) gin.HandlerFunc {
	root, err := filepath.Abs(dir)
	if err != nil {
		root = dir
	}
	index := filepath.Join(root, "index.html")
	return func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			response.ErrorWithCode(c, http.StatusNotFound, codeNotFound, "Not found")
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Status(http.StatusNotFound)
			return
		}
		clean := path.Clean("/" + c.Request.URL.Path)
		file := filepath.Join(root, filepath.FromSlash(clean))
		if info, err := os.Stat(file); err == nil && !info.IsDir() && strings.HasPrefix(file, root) {
			if strings.HasPrefix(clean, "/assets/") {
				// Viteのビルド成果物はファイル名にハッシュを含むため長期キャッシュできる。
				c.Header("Cache-Control", "public, max-age=31536000, immutable")
			}
			c.File(file)
			return
		}
		c.Header("Cache-Control", "no-cache")
		c.File(index)
	}
}
