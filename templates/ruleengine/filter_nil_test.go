package ruleengine_test

import (
	"testing"

	"github.com/magic-lib/go-plat-utils/conv"
	"github.com/magic-lib/go-plat-utils/templates/ruleengine"
)

// TestItemExprNil 验证 Filter / Find / Map 的元素表达式里可以用 nil、null 表示空值
func TestItemExprNil(t *testing.T) {
	accounts := []any{
		map[string]any{"account_no": "AC001"},
		map[string]any{"account_no": nil},
		map[string]any{"bank": "z"},
	}
	args := map[string]any{
		"list":     []any{"AC001", "AC002", nil},
		"accounts": accounts,
	}

	testCases := []struct {
		name string
		rule string
		want any
	}{
		{"Filter-去掉nil", `Filter(list, 'item != nil')`, []any{"AC001", "AC002"}},
		{"Filter-nil写在左边", `Filter(list, 'nil != item')`, []any{"AC001", "AC002"}},
		{"Filter-只留nil", `Filter(list, 'item == nil')`, []any{nil}},
		{"Filter-null同nil", `Filter(list, 'item != null')`, []any{"AC001", "AC002"}},
		{"Filter-字段为nil或缺失都去掉", `Filter(accounts, 'account_no != nil')`, []any{accounts[0]}},
		{"Filter-与Map组合", `Filter(Map(accounts, 'account_no'), 'item != nil')`, []any{"AC001"}},
		{"Find-第一个非nil", `Find(list, 'item != nil')`, "AC001"},
		{"Map-判断是否为nil", `Map(list, 'item == nil')`, []any{false, false, true}},
	}
	for _, tc := range testCases {
		got, err := ruleengine.NewEngineLogic().EvaluateString(tc.rule, args)
		if err != nil {
			t.Errorf("%s: EvaluateString(%q) err = %v", tc.name, tc.rule, err)
			continue
		}
		if !jsonEqual(t, got, tc.want) {
			t.Errorf("%s: EvaluateString(%q) = %v, want %v", tc.name, tc.rule, conv.String(got), conv.String(tc.want))
		}
	}
}

// TestFilterExprError 验证 Filter 的表达式执行出错且一个都没命中时返回错误，不再静默返回空数组（与 Find 一致）
func TestFilterExprError(t *testing.T) {
	args := map[string]any{"list": []any{1, 2, 3}}
	for _, rule := range []string{
		`Filter(list, 'item > notExist')`,
		`Find(list, 'item > notExist')`,
	} {
		got, err := ruleengine.NewEngineLogic().EvaluateString(rule, args)
		if err == nil {
			t.Errorf("EvaluateString(%q) 期望报错，实际返回 %v", rule, conv.String(got))
		}
	}
}
