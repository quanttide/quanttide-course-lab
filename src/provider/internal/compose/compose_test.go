package compose

import (
	"strings"
	"testing"

	"github.com/quanttide/course-lab-provider/internal/domain"
)

// TestPrompt 验证提示词包含框架槽位与例子填空。
func TestPrompt(t *testing.T) {
	c := New(nil)
	lesson := domain.FindLesson("1.3")
	if lesson == nil {
		t.Fatal("框架里应有课时 1.3")
	}
	prompt := c.Prompt("game", lesson)
	for _, want := range []string{
		"【课时框架】",
		"【例子填空】（游戏版（当前））",
		"验收①的问法＝看板上的指标在游戏里叫什么",
		"玩具版必须是 1.1 与 1.2 做出的那个作品",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("提示词缺少 %q", want)
		}
	}
}

// TestPromptNoFills 验证第二至四章课时只带贯穿作品说明。
func TestPromptNoFills(t *testing.T) {
	c := New(nil)
	lesson := domain.FindLesson("2.1")
	if lesson == nil {
		t.Fatal("框架里应有课时 2.1")
	}
	prompt := c.Prompt("store", lesson)
	if !strings.Contains(prompt, "贯穿作品＝学员自己做的门店系统") {
		t.Error("无填空课时应带贯穿作品说明")
	}
}

// TestParseModelJSON 验证宽容解析：代码围栏与前后杂讯都能剥掉。
func TestParseModelJSON(t *testing.T) {
	content := "```json\n{\"title\":\"做出你的第一个游戏\",\"scenes\":[\"a\",\"b\"],\"criteria\":[\"c\"]}\n```"
	parsed, err := parseModelJSON(content)
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if parsed.Title != "做出你的第一个游戏" || len(parsed.Scenes) != 2 || len(parsed.Criteria) != 1 {
		t.Errorf("解析结果不符：%+v", parsed)
	}
}

// TestParseModelJSONInvalid 验证缺数组时报错。
func TestParseModelJSONInvalid(t *testing.T) {
	if _, err := parseModelJSON(`{"title":"x"}`); err == nil {
		t.Error("缺 scenes/criteria 应报错")
	}
}
