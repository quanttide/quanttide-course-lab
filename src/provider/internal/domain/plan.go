// Package domain 定义方案组装的核心数据模型：框架层、例子层、方案层。
//
// 两层数据都来自课程文档《AI编程（vibe-coding）》的「三、方案」：
// 框架层（Framework）不含例子名物，带「随例子」槽位标注；
// 例子层（Example）是贯穿作品的名物填空与课时标题；
// 方案层（PlanLesson）是两层由大模型组合生成的正式文本。
package domain

// Lesson 是框架层的一个课时：结构、场景骨架与验收文案，不含例子名物。
type Lesson struct {
	No          string   `json:"no"`
	Title       string   `json:"title"`
	LessonID    string   `json:"lessonId"`
	Constraints []string `json:"constraints,omitempty"`
	Scenes      []string `json:"scenes"`
	Criteria    []string `json:"criteria"`
}

// Chapter 是章（Phase），含若干课时。
type Chapter struct {
	Name    string    `json:"name"`
	Lessons []*Lesson `json:"lessons"`
}

// Framework 是框架层全量：换例子一行不动。
type Framework struct {
	Meta     map[string]any `json:"meta"`
	Chapters []*Chapter     `json:"chapters"`
}

// ExampleLesson 是例子层一个课时的填空：课时标题与名物。
type ExampleLesson struct {
	Title string   `json:"title"`
	Fills []string `json:"fills"`
}

// Example 是一个例子版本（游戏版/门店版）。
type Example struct {
	Label    string                   `json:"label"`
	WorkForm string                   `json:"workForm"`
	Lessons  map[string]*ExampleLesson `json:"lessons"`
}

// PlanLesson 是方案层的一个课时：两层组合出的正式文本。
type PlanLesson struct {
	No             string            `json:"no"`
	Version        string            `json:"version"`
	LessonID       string            `json:"lessonId"`
	FrameworkTitle string            `json:"frameworkTitle"`
	Title          string            `json:"title"`
	Scenes         []string          `json:"scenes"`
	Criteria       []string          `json:"criteria"`
	CountCheck     map[string]string `json:"countCheck"`
	Usage          map[string]any    `json:"usage,omitempty"`
	Cached         bool              `json:"cached"`
}

// Plan 是方案层全量：一章或全课程的组装结果。
type Plan struct {
	Course  map[string]any `json:"course"`
	Version string         `json:"version"`
	Scope   string         `json:"scope"`
	Count   int            `json:"count"`
	Called  int            `json:"called"`
	Lessons []*PlanLesson  `json:"lessons"`
}
