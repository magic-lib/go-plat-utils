package ruleengine

import (
	"strings"
	"testing"
)

func TestRuleStatementsEvaluate(t *testing.T) {
	logic := NewEngineLogic()
	params := map[string]any{
		"t1": 1777597901, "t2": 1638050400, "unit": "day", "limit": 1000,
		"a": 3, "b": 8, "nid": "151024/92/1",
	}
	cases := []struct {
		rule string
		want any
	}{
		{"days = FloorToDigit(1, DateDiff(t1, t2, unit)); days >= limit", true},
		{"days = FloorToDigit(1, DateDiff(t1, t2, unit)); days", float64(1615)},
		{"score = Max(a, b) * 0.5; level = score >= 4 ? 'A' : 'B'; level == 'A' && score > 3", true},
		{"x = a + 1; x = x * 2; x", float64(8)},
		{"x = a + 1", float64(4)},
		{"x=a+b;x", float64(11)},
		{"x = a; x == 3;", true},
		{"s = 'a;b'; s", "a;b"},
		{"s = JavaScript('var y = 1; y + arg0', a); s", float64(4)},
		{"c = SubString(nid, -6); c == '4'", true},
		{"ok = a >= 3; ok", true},
		{"ok = a != 3; ok", false},
		{"a == 3", true},
	}
	for _, c := range cases {
		got, err := logic.EvaluateString(c.rule, params)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", c.rule, err)
		}
		if got != c.want {
			t.Fatalf("%s: got %#v (%T), want %#v (%T)", c.rule, got, got, c.want, c.want)
		}
	}
}

func TestRuleStatementsNotModifyParams(t *testing.T) {
	logic := NewEngineLogic()
	params := map[string]any{"a": 3}
	if _, err := logic.EvaluateString("x = a + 1; x > 3", params); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := params["x"]; ok || len(params) != 1 {
		t.Fatalf("caller params modified: %v", params)
	}
}

func TestRuleStatementsErrors(t *testing.T) {
	logic := NewEngineLogic()
	params := map[string]any{"a": 3, "score": 10}
	cases := []struct {
		rule    string
		wantErr string
	}{
		{"Max = a; Max", "和函数重名"},
		{"true = 1; a", "是关键字"},
		{"x = ; x", "赋值缺少表达式"},
		{"x = a + ; x", "第1句"},
		{"x = a; y + 1", "第2句"},
		{"x = a; z", "第2句"},
	}
	for _, c := range cases {
		_, err := logic.EvaluateString(c.rule, params)
		if err == nil || !strings.Contains(err.Error(), c.wantErr) {
			t.Fatalf("%s: want error containing %q, got %v", c.rule, c.wantErr, err)
		}
	}
}

func TestRuleStatementsOverrideParams(t *testing.T) {
	logic := NewEngineLogic()
	params := map[string]any{"a": 3, "score": 10}
	cases := []struct {
		rule string
		want any
	}{
		{"score = a + 1; score", float64(4)},
		{"score = score + 1; score", float64(11)},
		{"old = score; score = 1; old + score", float64(11)},
		{"score > 5", true},
	}
	for _, c := range cases {
		got, err := logic.EvaluateString(c.rule, params)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", c.rule, err)
		}
		if got != c.want {
			t.Fatalf("%s: got %#v, want %#v", c.rule, got, c.want)
		}
	}
	if params["score"] != 10 {
		t.Fatalf("caller params modified: %v", params)
	}
}

func TestRuleStatementsVarsShadow(t *testing.T) {
	logic := NewEngineLogic()
	vars, err := logic.Vars("score = score + 1; score > limit")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vars) != 2 || vars[0] != "score" || vars[1] != "limit" {
		t.Fatalf("vars = %v, want [score limit]", vars)
	}
}

func TestRuleStatementsVars(t *testing.T) {
	logic := NewEngineLogic()
	vars, err := logic.Vars("days = DateDiff(t1, t2, unit); ok = days >= limit; ok && a > 1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := map[string]bool{"t1": true, "t2": true, "unit": true, "limit": true, "a": true}
	if len(vars) != len(want) {
		t.Fatalf("vars = %v, want %v", vars, want)
	}
	for _, v := range vars {
		if !want[v] {
			t.Fatalf("vars = %v contains unexpected %s", vars, v)
		}
	}
}

func TestRuleStatementsRunRuleList(t *testing.T) {
	logic := NewEngineLogic()
	allData := map[string]any{"a": 3}
	ret, err := logic.RunRuleList([]*RuleInfo{
		{Key: "r1", RuleString: "x = a * 2; x + 1"},
	}, allData)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := ret[logic.getRetValueKey("r1")]; got != float64(7) {
		t.Fatalf("r1 = %#v, want 7", got)
	}
	if _, ok := ret["x"]; ok {
		t.Fatalf("local var leaked into allData: %v", ret)
	}
}
