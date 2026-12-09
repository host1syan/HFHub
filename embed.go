package main

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:web
var embedded embed.FS

// webFS 返回嵌入的 web 子文件系统
func webFS() (http.Handler, error) {
	sub, err := fs.Sub(embedded, "web")
	if err != nil {
		return nil, err
	}
	return http.FileServerFS(sub), nil
}
