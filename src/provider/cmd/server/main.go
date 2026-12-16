// Package main 是实验室 provider 的最小壳：只保留可运行的入口与健康检查，
// 上一轮方案组装实现已吸收进平台 provider（apps/qtcloud-course/src/provider）。
package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	log.Printf("course-lab-provider shell listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
