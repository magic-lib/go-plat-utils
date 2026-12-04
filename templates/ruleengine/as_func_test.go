package ruleengine

import (
	"testing"
	"time"
)

// TestAsConvert As(类型, 值)：把值转成指定类型，类型名不区分大小写
func TestAsConvert(t *testing.T) {
	const ts int64 = 1777597901
	params := map[string]any{"n": 12, "s": "34", "f": 3.7, "b": true, "none": nil, "neg": "-5", "ts": ts}
	cases := []struct {
		rule string
		want any
	}{
		// int / int64：返回 int64，小数直接截断
		{"As('int', '12')", int64(12)},
		{"As('int', n)", int64(12)},
		{"As('int64', s)", int64(34)},
		{"As('INT', '12')", int64(12)}, // 类型名不区分大小写
		{"As('int', neg)", int64(-5)},
		{"As('int', 12.9)", int64(12)},
		{"As('int', f)", int64(3)},
		{"As('int', true)", int64(1)},
		{"As('int', '')", int64(0)}, // 零值（空字符串、nil）返回 0，不报错
		{"As('int', none)", int64(0)},
		// float / float64：返回 float64，可直接与数字字面量比较、参与计算
		{"As('float', s)", float64(34)},
		{"As('float64', '1.5')", 1.5},
		{"As('float', s) == 34", true},
		{"As('float', s) > 3", true},
		{"As('float', s) + 1", float64(35)},
		{"As('float', '')", float64(0)}, // 零值返回 0
		{"As('float', none)", float64(0)},
		// string
		{"As('string', 12)", "12"},
		{"As('string', 12.5)", "12.5"},
		{"As('string', b)", "true"},
		{"As('string', none)", ""},
		{"As('string', s) == '34'", true},
		// bool
		{"As('bool', 'true')", true},
		{"As('bool', 'false')", false},
		{"As('bool', 1)", true},
		{"As('bool', 0)", false},
		{"As('bool', 'yes')", true},
		{"As('bool', '')", false},
		{"As('bool', none)", false}, // 零值返回 false
		// time：时间戳和日期字符串都能转
		{"As('time', ts)", time.Unix(ts, 0)},
		{"As('time', '2026-05-01 03:11:41')", time.Date(2026, 5, 1, 3, 11, 41, 0, time.Local)},
		// nil：始终返回 nil
		{"As('nil', 1)", nil},
	}
	r := NewEngineLogic()
	for _, c := range cases {
		got, err := r.EvaluateString(c.rule, params)
		if err != nil {
			t.Fatalf("%s: %v", c.rule, err)
		}
		if gotTime, ok := got.(time.Time); ok {
			if wantTime, ok := c.want.(time.Time); !ok || !gotTime.Equal(wantTime) {
				t.Errorf("%s = %v, want %v", c.rule, got, c.want)
			}
			continue
		}
		if got != c.want {
			t.Errorf("%s = %#v, want %#v", c.rule, got, c.want)
		}
	}
}

// TestAsConvertErrors 转换失败、类型不支持、参数个数不对时返回错误
func TestAsConvertErrors(t *testing.T) {
	r := NewEngineLogic()
	params := map[string]any{"none": nil}
	for _, rule := range []string{
		"As('int', 'abc')",
		"As('float', 'x')",
		"As('bool', 'abc')",
		"As('time', 'abc')",
		"As('xxx', 1)",
		"As('int')", "As()",
	} {
		if got, err := r.EvaluateString(rule, params); err == nil {
			t.Errorf("%s: expected error, got %#v", rule, got)
		}
	}
}
