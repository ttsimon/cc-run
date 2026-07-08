// Package source 把各来源的原始数据解析为 profile.Profile。
package source

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/ttsimon/cc-run/internal/profile"
)

// settingsConfig 对应 cc-switch settings_config 与自定义文件的 JSON 形状。
// env 值用 RawMessage 承接：cc-switch 实测会写入数字/布尔标量
// （如 CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC:1），而 env 注入进程本就都是
// 字符串，故此处宽松接收再统一强制转换，避免整条 profile 因单个非字符串值被丢弃。
type settingsConfig struct {
	Model string                     `json:"model"`
	Args  []string                   `json:"args"`
	Env   map[string]json.RawMessage `json:"env"`
}

// ParseSettingsConfig 将一段 settings_config JSON 解析为 Profile。
func ParseSettingsConfig(name string, src profile.Source, raw string) (profile.Profile, error) {
	var sc settingsConfig
	if err := json.Unmarshal([]byte(raw), &sc); err != nil {
		return profile.Profile{}, fmt.Errorf("解析 %q 的配置失败: %w", name, err)
	}
	env := make(map[string]string, len(sc.Env))
	for k, v := range sc.Env {
		s, err := envValueToString(v)
		if err != nil {
			return profile.Profile{}, fmt.Errorf("解析 %q 的 env[%q] 失败: %w", name, k, err)
		}
		env[k] = s
	}
	return profile.Profile{
		Name:    name,
		Source:  src,
		Model:   sc.Model,
		Args:    sc.Args,
		Env:     env,
		BaseURL: env["ANTHROPIC_BASE_URL"],
	}, nil
}

// envValueToString 把一个 JSON 标量（字符串/数字/布尔）转成环境变量字符串。
// 对象/数组等非标量视为非法值返回错误。
func envValueToString(raw json.RawMessage) (string, error) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", err
	}
	switch t := v.(type) {
	case string:
		return t, nil
	case bool:
		return strconv.FormatBool(t), nil
	case float64:
		// json 数字统一解析为 float64；用 -1 精度去掉多余小数（1 → "1"，1.5 → "1.5"）。
		return strconv.FormatFloat(t, 'f', -1, 64), nil
	case nil:
		return "", nil
	default:
		return "", fmt.Errorf("env 值不是标量: %s", string(raw))
	}
}
