package main

import (
	"log"
	"net/http"

	"github.com/quanttide/course-lab-provider/internal/compose"
	"github.com/quanttide/course-lab-provider/internal/config"
	"github.com/quanttide/course-lab-provider/internal/handler"
	"github.com/quanttide/course-lab-provider/internal/llm"
)

func main() {
	cfg := config.Load()
	mux := newRouter(cfg)
	log.Printf("course-lab-provider starting on %s (model=%s)", cfg.ListenAddr, cfg.LLMModel)
	if err := http.ListenAndServe(cfg.ListenAddr, withCORS(mux)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// withCORS 允许浏览器端跨域读内容 API。
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		h.Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// newRouter 创建并配置所有路由，可单独测试。
// 两层数据（框架/例子）内置在 domain 包，方案由大模型组装、内存缓存。
func newRouter(cfg *config.Config) *http.ServeMux {
	ph := handler.NewPlanHandler(compose.New(llm.New(cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel)))
	return buildMux(ph)
}

// buildMux 组装路由：两层数据只读下发，组装端点按需调大模型。
func buildMux(ph *handler.PlanHandler) *http.ServeMux {
	mux := http.NewServeMux()

	// 框架层 / 例子层（只读）
	mux.HandleFunc("GET /framework", ph.Framework)
	mux.HandleFunc("GET /examples", ph.Examples)
	mux.HandleFunc("GET /examples/{version}", ph.Example)

	// 方案层：prompt 不花钱，compose/plan 调大模型
	mux.HandleFunc("GET /prompt/{version}/{no}", ph.Prompt)
	mux.HandleFunc("GET /compose/{version}/{no}", ph.Compose)
	mux.HandleFunc("GET /plan/{version}", ph.Plan)

	// 可视化页面与健康检查
	mux.HandleFunc("GET /{$}", ph.Page)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	return mux
}
