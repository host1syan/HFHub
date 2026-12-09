// hfhub — HuggingFace 存储管理器
// 多 token / 多仓库管理、目录浏览、定时同步、压缩上传、super-squash。
// 单二进制，内置 Web UI，默认监听 127.0.0.1:8787。
package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"hfhub/internal/api"
	"hfhub/internal/sched"
	"hfhub/internal/store"
	"hfhub/internal/sync"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8787", "监听地址")
	flag.Parse()

	st, err := store.New()
	if err != nil {
		log.Fatalf("初始化存储失败: %v", err)
	}
	runner := &syncer.Runner{St: st}
	sc := sched.New(st, runner)
	sc.Start()

	srv := api.New(st, sc, runner)

	// 静态 UI（web/ 目录，嵌入失败则直接读盘）
	h := http.Handler(srv.Handler())
	if sub, err := webFS(); err == nil {
		mux := http.NewServeMux()
		mux.Handle("/api/", srv.Handler())
		mux.Handle("/", sub)
		h = mux
	} else {
		log.Printf("静态资源嵌入不可用，仅 API 模式: %v", err)
	}

	log.Printf("hfhub 已启动: http://%s", *addr)
	if home := os.Getenv("HFHUB_HOME"); home != "" {
		log.Printf("配置目录: %s", home)
	}
	if err := http.ListenAndServe(*addr, h); err != nil {
		log.Fatal(err)
	}
}
