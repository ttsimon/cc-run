package source

import (
	"testing"

	"github.com/ttsimon/cc-run/internal/profile"
)

func TestParseSettingsConfig_火山(t *testing.T) {
	raw := `{"model":"sonnet","env":{"ANTHROPIC_AUTH_TOKEN":"ark-FAKE0000","ANTHROPIC_BASE_URL":"https://ark.cn-beijing.volces.com/api/coding","ANTHROPIC_DEFAULT_OPUS_MODEL":"glm-5.1"}}`
	p, err := ParseSettingsConfig("火山 Coding Plan", profile.SourceCCSwitch, raw)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if p.Name != "火山 Coding Plan" || p.Source != profile.SourceCCSwitch {
		t.Errorf("名字/来源错误: %+v", p)
	}
	if p.Model != "sonnet" {
		t.Errorf("Model = %q, want sonnet", p.Model)
	}
	if p.Env["ANTHROPIC_DEFAULT_OPUS_MODEL"] != "glm-5.1" {
		t.Errorf("env 缺失: %+v", p.Env)
	}
	if p.BaseURL != "https://ark.cn-beijing.volces.com/api/coding" {
		t.Errorf("BaseURL = %q", p.BaseURL)
	}
}

func TestParseSettingsConfig_DeepSeek无顶层model(t *testing.T) {
	raw := `{"env":{"ANTHROPIC_BASE_URL":"https://api.deepseek.com/anthropic","ANTHROPIC_MODEL":"deepseek-v4-pro"}}`
	p, err := ParseSettingsConfig("DeepSeek", profile.SourceCustom, raw)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if p.Model != "" {
		t.Errorf("Model 应为空, got %q", p.Model)
	}
	if p.Env["ANTHROPIC_MODEL"] != "deepseek-v4-pro" {
		t.Errorf("env 错误: %+v", p.Env)
	}
}

func TestParseSettingsConfig_非字符串env标量转成字符串(t *testing.T) {
	// cc-switch 实测会写入数字/布尔标量（如 MiniMax 的
	// CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC:1），env 注入本就都是字符串，
	// 应容忍并强制转换，而非整条解析失败被丢弃。
	raw := `{"env":{"ANTHROPIC_BASE_URL":"https://api.minimaxi.com/anthropic","CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC":1,"SOME_FLAG":true,"SOME_FLOAT":1.5}}`
	p, err := ParseSettingsConfig("MiniMax", profile.SourceCCSwitch, raw)
	if err != nil {
		t.Fatalf("非字符串标量不应导致解析失败: %v", err)
	}
	if p.Env["CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC"] != "1" {
		t.Errorf("数字应转成 \"1\", got %q", p.Env["CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC"])
	}
	if p.Env["SOME_FLAG"] != "true" {
		t.Errorf("布尔应转成 \"true\", got %q", p.Env["SOME_FLAG"])
	}
	if p.Env["SOME_FLOAT"] != "1.5" {
		t.Errorf("浮点应转成 \"1.5\", got %q", p.Env["SOME_FLOAT"])
	}
	if p.BaseURL != "https://api.minimaxi.com/anthropic" {
		t.Errorf("BaseURL = %q", p.BaseURL)
	}
}

func TestParseSettingsConfig_无env也不报错(t *testing.T) {
	p, err := ParseSettingsConfig("default", profile.SourceCCSwitch, `{"model":"opus"}`)
	if err != nil {
		t.Fatalf("不应报错: %v", err)
	}
	if p.Env == nil {
		t.Error("Env 应初始化为空 map 而非 nil")
	}
}

func TestParseSettingsConfig_坏JSON报错(t *testing.T) {
	if _, err := ParseSettingsConfig("bad", profile.SourceCustom, `{not json`); err == nil {
		t.Error("坏 JSON 应返回错误")
	}
}

func TestParse_读取per_profile_args(t *testing.T) {
	raw := `{"model":"sonnet","args":["--verbose"],"env":{"ANTHROPIC_BASE_URL":"http://x"}}`
	p, err := ParseSettingsConfig("demo", profile.SourceCustom, raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Args) != 1 || p.Args[0] != "--verbose" {
		t.Errorf("args 未解析: %+v", p.Args)
	}
}
