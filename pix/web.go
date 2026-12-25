package pix

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed web
var webAssets embed.FS

func ServeWeb(next http.Handler) http.Handler {
	files, err := fs.Sub(webAssets, "web")
	if err != nil {
		panic(err)
	}
	pix := http.StripPrefix("/pix", http.FileServer(http.FS(files)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/pix/") {
			pix.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
