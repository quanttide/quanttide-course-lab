// Package handler 提供方案组装的 HTTP 处理器：两层数据下发与大模型组装。
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/quanttide/course-lab-provider/internal/compose"
	"github.com/quanttide/course-lab-provider/internal/domain"
)

// PlanHandler 提供框架层/例子层读取与方案组装。
type PlanHandler struct {
	composer *compose.Composer
}

// NewPlanHandler 创建方案组装 handler。
func NewPlanHandler(c *compose.Composer) *PlanHandler {
	return &PlanHandler{composer: c}
}

// Framework 下发框架层全量。
func (h *PlanHandler) Framework(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, domain.FrameworkData)
}

// Examples 下发例子层全量（两版）。
func (h *PlanHandler) Examples(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, domain.Examples)
}

// Example 下发单个例子版本。
func (h *PlanHandler) Example(w http.ResponseWriter, r *http.Request) {
	version := r.PathValue("version")
	example, ok := domain.Examples[version]
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "版本只有 game / store"})
		return
	}
	writeJSON(w, http.StatusOK, example)
}

// Prompt 下发给大模型的完整提示词，不调用模型、不花钱。
func (h *PlanHandler) Prompt(w http.ResponseWriter, r *http.Request) {
	version, no := r.PathValue("version"), r.PathValue("no")
	if _, ok := domain.Examples[version]; !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "版本只有 game / store"})
		return
	}
	lesson := domain.FindLesson(no)
	if lesson == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "框架里没有课时 " + no})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"system": "见 compose.systemPrompt",
		"user":   h.composer.Prompt(version, lesson),
	})
}

// Compose 组装单课时（大模型计算，命中缓存免费）。
func (h *PlanHandler) Compose(w http.ResponseWriter, r *http.Request) {
	version, no := r.PathValue("version"), r.PathValue("no")
	if _, ok := domain.Examples[version]; !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "版本只有 game / store"})
		return
	}
	result, err := h.composer.Compose(version, no)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// Plan 组装一章（scope=ch1，默认）或全课程（scope=all）。
func (h *PlanHandler) Plan(w http.ResponseWriter, r *http.Request) {
	version := r.PathValue("version")
	if _, ok := domain.Examples[version]; !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "版本只有 game / store"})
		return
	}
	scope := r.URL.Query().Get("scope")
	if scope == "" {
		scope = "ch1"
	}
	if scope != "ch1" && scope != "all" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "scope 只支持 ch1 / all"})
		return
	}
	plan, err := h.composer.Plan(version, scope)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

// Page 下发可视化页面：左侧选课组装，右侧对照框架与结果。
func (h *PlanHandler) Page(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(pageHTML))
}

// writeJSON 写入 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
