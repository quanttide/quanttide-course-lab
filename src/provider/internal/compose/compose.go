// Package compose 把框架层与例子层交给大模型，组装出正式文本（方案层）。
//
// 组合规则来自课程文档：正式文本由两层组合生成——课时框架给出结构与验收文案，
// 贯穿例子填入名物；条数与框架严格一致。
package compose

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/quanttide/course-lab-provider/internal/domain"
	"github.com/quanttide/course-lab-provider/internal/llm"
)

// systemPrompt 是组装器的固定指令：槽位替换、条数守恒、只出 JSON。
const systemPrompt = `你是课程正式文本组装器。输入是某课时的“课时框架”（部分条目带“随例子”槽位标注）与“例子填空”。任务：把填空套进框架，产出该课时的正式文本。

规则：
1. 没有槽位标注的条目原样保留，一个字都不改；
2. 带“（××随例子）”标注的条目，按填空改写成通顺的正式文案，语义与语气和框架一致；
3. 改写后的文案里不得残留“随例子”“对象”“问法”“动作”“核心”“是什么”等槽位标注字样，也不得把填空以“（对象：…）”的形式附在句尾——要把填空融进句子；
4. 课时标题用填空给出的例子版标题；若填空没有给标题，沿用框架标题；
5. scenes 与 criteria 的条数、顺序与框架完全一致，不增不减、不合并拆分；
6. 只输出一个 JSON 对象，格式：{"title":"...","scenes":["..."],"criteria":["..."]}，不要输出任何其他文字。`

// Composer 持有大模型客户端与组装缓存（内存级，重启即失）。
type Composer struct {
	LLM   *llm.Client
	mu    sync.Mutex
	cache map[string]*domain.PlanLesson // key: version/no
}

// New 创建组装器。
func New(l *llm.Client) *Composer {
	return &Composer{LLM: l, cache: map[string]*domain.PlanLesson{}}
}

// Prompt 组装发给大模型的用户提示词（不调用模型，供 /prompt 端点与调试用）。
func (c *Composer) Prompt(version string, lesson *domain.Lesson) string {
	example := domain.Examples[version]
	var b strings.Builder
	b.WriteString("【课时框架】\n")
	fmt.Fprintf(&b, "课时编号：%s\n", lesson.No)
	fmt.Fprintf(&b, "框架标题：%s\n", lesson.Title)
	fmt.Fprintf(&b, "课时 ID：%s\n", lesson.LessonID)
	if len(lesson.Constraints) > 0 {
		fmt.Fprintf(&b, "约束：%s\n", strings.Join(lesson.Constraints, "；"))
	}
	fmt.Fprintf(&b, "场景（%d 条）：\n", len(lesson.Scenes))
	for i, scene := range lesson.Scenes {
		fmt.Fprintf(&b, "%d. %s\n", i+1, scene)
	}
	fmt.Fprintf(&b, "验收标准（%d 条）：\n", len(lesson.Criteria))
	for i, criterion := range lesson.Criteria {
		fmt.Fprintf(&b, "%d. %s\n", i+1, criterion)
	}
	b.WriteString("\n【例子填空】")
	fmt.Fprintf(&b, "（%s）\n", example.Label)
	if el, ok := example.Lessons[lesson.No]; ok {
		fmt.Fprintf(&b, "课时标题＝%s\n", el.Title)
		for _, fill := range el.Fills {
			fmt.Fprintf(&b, "- %s\n", fill)
		}
	} else {
		fmt.Fprintf(&b, "本课时无专属填空；贯穿作品＝%s，文案中的“作品”均指它\n", example.WorkForm)
	}
	b.WriteString("\n请按规则输出 JSON。")
	return b.String()
}

// Compose 组装单课时，命中缓存直接返回。
func (c *Composer) Compose(version, no string) (*domain.PlanLesson, error) {
	lesson := domain.FindLesson(no)
	if lesson == nil {
		return nil, fmt.Errorf("框架里没有课时 %s", no)
	}
	key := version + "/" + no
	c.mu.Lock()
	if hit, ok := c.cache[key]; ok {
		c.mu.Unlock()
		out := *hit
		out.Cached = true
		return &out, nil
	}
	c.mu.Unlock()

	content, usage, err := c.LLM.Chat(systemPrompt, c.Prompt(version, lesson))
	if err != nil {
		return nil, err
	}
	parsed, err := parseModelJSON(content)
	if err != nil {
		return nil, err
	}
	result := &domain.PlanLesson{
		No:             no,
		Version:        domain.Examples[version].Label,
		LessonID:       lesson.LessonID,
		FrameworkTitle: lesson.Title,
		Title:          parsed.Title,
		Scenes:         parsed.Scenes,
		Criteria:       parsed.Criteria,
		CountCheck: map[string]string{
			"scenes":   fmt.Sprintf("%d/%d", len(parsed.Scenes), len(lesson.Scenes)),
			"criteria": fmt.Sprintf("%d/%d", len(parsed.Criteria), len(lesson.Criteria)),
		},
		Usage:  usage,
		Cached: false,
	}
	c.mu.Lock()
	c.cache[key] = result
	c.mu.Unlock()
	out := *result
	return &out, nil
}

// Plan 组装一章（scope=ch1）或全课程（scope=all），逐课调用、命中缓存不重复计费。
func (c *Composer) Plan(version, scope string) (*domain.Plan, error) {
	plan := &domain.Plan{
		Course:  map[string]any{"courseKey": domain.FrameworkData.Meta["courseKey"], "name": domain.FrameworkData.Meta["name"]},
		Version: domain.Examples[version].Label,
		Scope:   scope,
	}
	for _, chapter := range domain.FrameworkData.Chapters {
		if scope == "ch1" && !strings.HasPrefix(chapter.Name, "第一章") {
			continue
		}
		for _, lesson := range chapter.Lessons {
			result, err := c.Compose(version, lesson.No)
			if err != nil {
				return nil, err
			}
			if !result.Cached {
				plan.Called++
			}
			plan.Lessons = append(plan.Lessons, result)
		}
	}
	plan.Count = len(plan.Lessons)
	return plan, nil
}

// modelJSON 是模型输出的目标结构。
type modelJSON struct {
	Title    string   `json:"title"`
	Scenes   []string `json:"scenes"`
	Criteria []string `json:"criteria"`
}

var fenceRe = regexp.MustCompile("(?s)^```(?:json)?\\s*|\\s*```$")

// parseModelJSON 宽容解析模型输出：剥掉代码围栏，取首尾大括号之间的 JSON。
func parseModelJSON(content string) (*modelJSON, error) {
	text := fenceRe.ReplaceAllString(strings.TrimSpace(content), "")
	start, end := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		return nil, fmt.Errorf("模型输出里没有 JSON：%.200s", content)
	}
	var parsed modelJSON
	if err := json.Unmarshal([]byte(text[start:end+1]), &parsed); err != nil {
		return nil, fmt.Errorf("模型 JSON 解析失败：%w", err)
	}
	if len(parsed.Scenes) == 0 || len(parsed.Criteria) == 0 {
		return nil, fmt.Errorf("模型 JSON 缺少 scenes/criteria 数组")
	}
	return &parsed, nil
}
