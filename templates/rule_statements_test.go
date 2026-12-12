package templates

import "testing"

func TestRuleExprEngineStatements(t *testing.T) {
	e := NewRuleExprEngine()
	params := map[string]any{
		"user":  map[string]any{"reg_date": 1638050400},
		"now":   1777597901,
		"unit":  "year",
		"limit": 3,
	}
	cases := []struct {
		expr string
		want any
	}{
		{"n = DateDiff(now, {{user.reg_date}}, unit); n >= limit", true},
		{"n = DateDiff(now, {{user.reg_date}}, unit); n", float64(4)},
	}
	for _, c := range cases {
		got, err := e.RunString(c.expr, params)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", c.expr, err)
		}
		if got != c.want {
			t.Fatalf("%s: got %#v (%T), want %#v", c.expr, got, got, c.want)
		}
	}
}
