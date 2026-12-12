package ruleengine

import "testing"

// 普通规则里 nil、null 作为空值字面量使用
func TestNilLiteral(t *testing.T) {
	logic := NewEngineLogic()
	params := map[string]any{
		"a":    5,
		"n":    nil,
		"user": map[string]any{"name": nil, "age": 20},
	}
	cases := []struct {
		rule string
		want any
	}{
		{"n == nil", true},
		{"n == null", true},
		{"n != nil", false},
		{"a == nil", false},
		{"a != null", true},
		{"nil", nil},
		{"(n == nil) && (a != nil)", true},
		{"In(nil, Array(1, 2))", false},
		{"n == nil ? 'empty' : 'has'", "empty"},
		{"a == nil ? 'empty' : 'has'", "has"},
		{"[user.name] == nil && [user.age] != nil", true},
		{"Len(Filter(Array(1, 2), 'item != nil'))", float64(2)},
		{"x = n; x == null", true},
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
	if _, ok := params["nil"]; ok {
		t.Fatalf("caller params modified: %v", params)
	}
}

// nil、null 是关键字（同 true/false），参数里有同名 key 也不会被当成变量
func TestNilLiteralIsKeyword(t *testing.T) {
	got, err := NewEngineLogic().EvaluateString("null", map[string]any{"null": "N/A"})
	if err != nil || got != nil {
		t.Fatalf("got %#v, %v; want nil", got, err)
	}
}

// 不传任何参数也能用
func TestNilLiteralWithoutParams(t *testing.T) {
	got, err := NewEngineLogic().EvaluateString("nil == null", map[string]any{})
	if err != nil || got != true {
		t.Fatalf("got %#v, %v; want true", got, err)
	}
}

// Vars 不把 nil、null 当成需要外部传入的变量
func TestNilLiteralVars(t *testing.T) {
	vars, err := NewEngineLogic().Vars("n == nil || m != null")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vars) != 2 || vars[0] != "n" || vars[1] != "m" {
		t.Fatalf("vars = %v, want [n m]", vars)
	}
}
