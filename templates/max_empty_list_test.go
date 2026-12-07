package templates_test

import (
	"testing"

	"github.com/magic-lib/go-plat-utils/conv"
	"github.com/magic-lib/go-plat-utils/templates"
)

// Max/Min 遇到空列表返回 0，包括嵌套路径变量（如 steps.A1__x.responses.list）取到空列表的情况
func TestRunStringMaxMinEmptyList(t *testing.T) {
	e := templates.NewRuleExprEngine()
	stepArgs := func(list []any) map[string]any {
		return map[string]any{"steps": map[string]any{"A1__x": map[string]any{"responses": map[string]any{"list": list}}}}
	}
	cases := []struct {
		name string
		expr string
		args map[string]any
		want float64
	}{
		{"Max嵌套空列表", "Max(Map([steps.A1__x.responses.list], '[item.imscore]'))", stepArgs([]any{}), 0},
		{"Min嵌套空列表", "Min(Map([steps.A1__x.responses.list], '[item.imscore]'))", stepArgs([]any{}), 0},
		{"Max顶层空列表", "Max([x])", map[string]any{"x": []any{}}, 0},
		{"Min顶层空列表", "Min([x])", map[string]any{"x": []any{}}, 0},
		{"Max有数据", "Max(Map([steps.A1__x.responses.list], '[item.imscore]'))",
			stepArgs([]any{map[string]any{"imscore": 60}, map[string]any{"imscore": 85.5}}), 85.5},
		{"Min有数据", "Min(Map([steps.A1__x.responses.list], '[item.imscore]'))",
			stepArgs([]any{map[string]any{"imscore": 60}, map[string]any{"imscore": 85.5}}), 60},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v, err := e.RunString(c.expr, c.args)
			if err != nil {
				t.Fatalf("RunString err: %v", err)
			}
			got, cErr := conv.Convert[float64](v)
			if cErr != nil || got != c.want {
				t.Fatalf("want %v, got %#v", c.want, v)
			}
		})
	}
}
