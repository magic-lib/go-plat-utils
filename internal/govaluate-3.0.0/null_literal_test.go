package govaluate

import "testing"

// nil、null 作为空值字面量
func TestNullLiteral(t *testing.T) {
	cases := []struct {
		expr   string
		params map[string]interface{}
		want   interface{}
	}{
		{"nil", nil, nil},
		{"null", nil, nil},
		{"a == nil", map[string]interface{}{"a": nil}, true},
		{"a == null", map[string]interface{}{"a": 1.0}, false},
		{"a != nil && b == null", map[string]interface{}{"a": "x", "b": nil}, true},
		{"nil == null", nil, true},
		{"a == nil ? 'empty' : 'has'", map[string]interface{}{"a": nil}, "empty"},
		{"(a == nil)", map[string]interface{}{"a": nil}, true},
	}
	for _, c := range cases {
		expr, err := NewEvaluableExpression(c.expr)
		if err != nil {
			t.Fatalf("%s: parse error: %v", c.expr, err)
		}
		got, err := expr.Evaluate(c.params)
		if err != nil {
			t.Fatalf("%s: evaluate error: %v", c.expr, err)
		}
		if got != c.want {
			t.Fatalf("%s: got %#v, want %#v", c.expr, got, c.want)
		}
	}
}

// nil、null 不再出现在变量列表里，并能转成 SQL 的 NULL
func TestNullLiteralTokensAndSQL(t *testing.T) {
	expr, err := NewEvaluableExpression("a == nil")
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if vars := expr.Vars(); len(vars) != 1 || vars[0] != "a" {
		t.Fatalf("vars = %v, want [a]", vars)
	}
	sql, err := expr.ToSQLQuery()
	if err != nil {
		t.Fatalf("ToSQLQuery error: %v", err)
	}
	if sql != "[a] = NULL" {
		t.Fatalf("sql = %q", sql)
	}
}
