package webassets

import (
	"embed"
	"io/fs"
)

// all: 前缀是必须的——Go 的 embed 默认排除文件名以 _ 或 . 开头的文件，
// 而 Vite 拆包会产出 _plugin-vue_export-helper-*.js，被排除后服务端会回退到
// index.html，浏览器按模块脚本严格 MIME 校验直接拒绝执行，整个应用起不来。
//go:embed all:dist
var embedded embed.FS

func Dist() (fs.FS, error) {
	return fs.Sub(embedded, "dist")
}
