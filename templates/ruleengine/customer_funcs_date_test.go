package ruleengine_test

import (
	"fmt"
	"github.com/magic-lib/go-plat-utils/templates"
	"testing"
	"time"

	"github.com/magic-lib/go-plat-utils/conv"
	"github.com/magic-lib/go-plat-utils/templates/ruleengine"
)

// baseTime 用例里统一使用的时间，时间戳类断言都由它算出来，避免受时区影响
var baseTime = time.Date(2024, 1, 2, 3, 4, 5, 0, time.Local)

// shiftUnix 在 baseTime 基础上按 年/时/天 平移后取秒级时间戳，避免硬编码时区相关的值
func shiftUnix(years, hours, days int) int64 {
	return baseTime.AddDate(years, 0, days).Add(time.Duration(hours) * time.Hour).Unix()
}

// dateFuncArgs 所有时间用例共用的变量表
func dateFuncArgs() map[string]any {
	return map[string]any{
		"t1": "2024-01-02 03:04:05",
		"t2": "2024-03-04 05:06:07",
		"ts": baseTime.Unix(),
	}
}

func TestDateFunction(t *testing.T) {
	testCases := []struct {
		name  string
		rule  string
		want  any
		isErr bool
	}{
		// DateFormat
		{"格式化-默认返回秒时间戳", `DateFormat('2024-01-02 03:04:05')`, baseTime.Unix(), false},
		{"格式化-默认与 unix 一致", `DateFormat(t1) == DateFormat(t1, 'unix')`, true, false},
		{"格式化-自定义", `DateFormat('2024-01-02 03:04:05', '2006/01/02')`, "2024/01/02", false},
		{"格式化-变量", `DateFormat(t1, '2006年01月02日')`, "2024年01月02日", false},
		{"格式化-时间戳入参", `DateFormat(ts, '2006-01-02 15:04:05')`, "2024-01-02 03:04:05", false},
		{"格式化-unix", `DateFormat('2024-01-02 03:04:05', 'unix')`, baseTime.Unix(), false},
		{"格式化-unixmilli", `DateFormat('2024-01-02 03:04:05', 'unixmilli')`, baseTime.UnixMilli(), false},
		{"格式化-非法时间", `DateFormat('abc')`, nil, true},

		// DateAdd（默认返回秒级时间戳）
		{"加-默认按天返回秒时间戳", `DateAdd('2024-01-02 03:04:05', 1)`, shiftUnix(0, 0, 1), false},
		{"加-默认与 unix 一致", `DateAdd(t1, 1) == DateAdd(t1, 1, 'day', 'unix')`, true, false},
		{"加-默认按天可用差值验证", `DateDiff(DateAdd(t1, 1), t1, 'day')`, 1.0, false},
		{"加-指定小时", `DateAdd('2024-01-02 03:04:05', 2, 'hour')`, shiftUnix(0, 2, 0), false},
		{"加-指定月份", `DateAdd('2024-01-02 03:04:05', 1, 'month', '2006-01-02')`, "2024-02-02", false},
		{"加-跨月进位", `DateAdd('2024-01-31 03:04:05', 1, 'month', '2006-01-02')`, "2024-03-02", false},
		{"加-指定年份", `DateAdd('2024-01-02 03:04:05', 1, 'year', '2006-01-02')`, "2025-01-02", false},
		{"加-指定周", `DateAdd('2024-01-02 03:04:05', 1, 'week', '2006-01-02')`, "2024-01-09", false},
		{"加-负数等于减", `DateAdd('2024-01-02 03:04:05', -1, 'day', '2006-01-02')`, "2024-01-01", false},
		{"加-指定输出格式", `DateAdd('2024-01-02 03:04:05', 1, 'day', '2006/01/02')`, "2024/01/03", false},
		{"加-可直接参与算术", `DateAdd(t1, 1, 'day')-DateFormat(t1)`, 86400, false},
		{"加-单位非法", `DateAdd('2024-01-02 03:04:05', 1, 'xx')`, nil, true},

		// DateDiff
		{"差-默认按秒", `DateDiff('2024-01-02 03:04:06', '2024-01-02 03:04:05')`, 1, false},
		{"差-指定小时", `DateDiff('2024-01-02 05:04:05', '2024-01-02 03:04:05', 'hour')`, 2, false},
		{"差-不足一小时为小数", `DateDiff('2024-01-02 04:04:05', '2024-01-02 03:04:05', 'day')`, 1.0 / 24, false},
		{"差-负数表示前者更早", `DateDiff('2024-01-01 03:04:05', '2024-01-02 03:04:05')`, -86400, false},
		{"差-按天", `DateDiff('2024-01-05 03:04:05', '2024-01-02 03:04:05', 'day')`, 3, false},
		{"差-按周", `DateDiff('2024-01-16 03:04:05', '2024-01-02 03:04:05', 'week')`, 2, false},
		{"差-按月", `DateDiff('2024-03-04 05:06:07', '2024-01-02 03:04:05', 'month')`, 2, false},
		{"差-不足一月不计", `DateDiff('2024-03-01 03:04:05', '2024-01-02 03:04:05', 'month')`, 1, false},
		{"差-按年", `DateDiff('2026-01-02 03:04:05', '2024-01-02 03:04:05', 'year')`, 2, false},

		// DateIsAfter / DateIsBefore
		//{"晚于-成立", `DateIsAfter('2024-03-04 05:06:07', '2024-01-02 03:04:05')`, true, false},
		//{"晚于-不成立", `DateIsAfter('2024-01-02 03:04:05', '2024-03-04 05:06:07')`, false, false},
		//{"晚于-相等为false", `DateIsAfter('2024-01-02 03:04:05', '2024-01-02 03:04:05')`, false, false},
		//{"早于-成立", `DateIsBefore('2024-01-02 03:04:05', '2024-03-04 05:06:07')`, true, false},
		//{"早于-不成立", `DateIsBefore('2024-03-04 05:06:07', '2024-01-02 03:04:05')`, false, false},
		//{"比较-入参是变量", `DateIsBefore(t1, t2)`, true, false},
		//{"比较-非法时间", `DateIsBefore('abc', t2)`, nil, true},

		// 组合使用
		{"组合-Now往后推一天", `DateDiff(DateAdd(Now(), 1, 'day'), Now(), 'day')`, 1, false},
		{"组合-格式化后比较", `DateFormat('2024-01-02 03:04:05', '2006-01-02') < '2024-02-01'`, true, false},
	}

	for _, tc := range testCases {
		got, err := ruleengine.NewEngineLogic().EvaluateString(tc.rule, dateFuncArgs())
		if tc.isErr {
			if err == nil {
				t.Errorf("%s: 期望报错，实际返回 %v", tc.name, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: EvaluateString(%q) err = %v", tc.name, tc.rule, err)
			continue
		}
		gotStr, wantStr := conv.String(got), conv.String(tc.want)
		if gotStr != wantStr {
			t.Errorf("%s: EvaluateString(%q) = %v, want %v", tc.name, tc.rule, gotStr, wantStr)
		}
	}
}

// TestNowFunction Now 没有固定返回值，单独校验格式与内容范围
func TestNowFunction(t *testing.T) {
	before := time.Now().Add(-1 * time.Minute)
	after := time.Now().Add(1 * time.Minute)

	//默认格式
	got, err := ruleengine.NewEngineLogic().EvaluateString(`Now()`, nil)
	if err != nil {
		t.Fatalf("Now() err = %v", err)
	}
	gotStr := conv.String(got)
	gotTime, err := conv.Convert[time.Time](gotStr)
	if err != nil {
		t.Fatalf("Now() 返回值 %q 不是可解析的时间：%v", gotStr, err)
	}
	if gotTime.Before(before) || gotTime.After(after) {
		t.Errorf("Now() = %v, 期望在 %v ~ %v 之间", gotTime, before, after)
	}

	//指定格式
	got, err = ruleengine.NewEngineLogic().EvaluateString(`Now('2006/01/02')`, nil)
	if err != nil {
		t.Fatalf("Now('2006/01/02') err = %v", err)
	}
	if _, err := time.Parse("2006/01/02", conv.String(got)); err != nil {
		t.Errorf("Now('2006/01/02') = %v, 不符合指定格式：%v", got, err)
	}

	//unix 时间戳
	got, err = ruleengine.NewEngineLogic().EvaluateString(`Now('unix')`, nil)
	if err != nil {
		t.Fatalf("Now('unix') err = %v", err)
	}
	ts, err := conv.Convert[int64](got)
	if err != nil {
		t.Fatalf("Now('unix') = %v, 不是数字：%v", got, err)
	}
	if ts < before.Unix() || ts > after.Unix() {
		t.Errorf("Now('unix') = %v, 期望在 %v ~ %v 之间", ts, before.Unix(), after.Unix())
	}
}
func TestNowFunction1(t *testing.T) {
	ruleExpr := templates.NewRuleExprEngine()
	newArgs, _ := ruleExpr.RunString("Now()", nil)
	fmt.Println(newArgs)

	newArgs2, _ := ruleExpr.RunString("DateFormat('2026-10-05 00:23:45')", nil)
	fmt.Println(newArgs2)
	newArgs3, _ := ruleExpr.RunString("DateAdd('2026-10-05 03:04:05', 1)", nil)
	fmt.Println(newArgs3)
}

// TestDateFormatTimestamp DateFormat 传时间戳 + Go 日期格式，取出对应日期。
// 期望值由 time.Unix 按本机时区算出，与 DateFormat 一致，不受运行环境时区影响
func TestDateFormatTimestamp(t *testing.T) {
	const ts int64 = 1777597901
	tsTime := time.Unix(ts, 0)
	params := map[string]any{
		"ts":         ts,              // 秒级整数
		"tsInt":      int(ts),         // int
		"tsStr":      "1777597901",    // 字符串
		"tsFloat":    float64(ts),     // float64
		"tsMilli":    ts * 1000,       // 毫秒级，自动识别
		"tsMilliStr": "1777597901000", // 毫秒级字符串
	}
	cases := []struct {
		rule string
		want any
	}{
		{"DateFormat(1777597901, '2006-01-02')", tsTime.Format("2006-01-02")},
		{"As('int', DateFormat(1777597901, '02'))", float64(tsTime.Day())}, // 取出日并转成整数
		{"DateFormat(1777597901, '2006-01-02 15:04:05')", tsTime.Format("2006-01-02 15:04:05")},
		{"DateFormat(ts, '2006-01-02 15:04:05')", tsTime.Format("2006-01-02 15:04:05")},
		{"DateFormat(tsInt, '2006-01-02')", tsTime.Format("2006-01-02")},
		{"DateFormat(tsStr, '2006-01-02')", tsTime.Format("2006-01-02")},
		{"DateFormat(tsFloat, '2006-01-02')", tsTime.Format("2006-01-02")},
		{"DateFormat(tsMilli, '2006-01-02 15:04:05')", tsTime.Format("2006-01-02 15:04:05")},
		{"DateFormat(tsMilliStr, '2006-01-02')", tsTime.Format("2006-01-02")},
		{"DateFormat(1777597901000, '2006-01-02')", tsTime.Format("2006-01-02")},
		{"DateFormat(ts, '2006/01/02')", tsTime.Format("2006/01/02")},
		{"DateFormat(ts, '2006-01')", tsTime.Format("2006-01")},
		{"DateFormat(ts, '15:04')", tsTime.Format("15:04")},
		{"DateFormat(ts)", float64(ts)},                     // 不传格式时返回秒级时间戳
		{"DateFormat(ts, 'unixmilli')", float64(ts * 1000)}, // 转毫秒时间戳
		{"DateFormat(ts, 'yyyy-MM-dd')", "yyyy-MM-dd"},      // 只认 Go 的格式写法，yyyy-MM-dd 会原样返回
	}
	r := ruleengine.NewEngineLogic()
	for _, c := range cases {
		got, err := r.EvaluateString(c.rule, params)
		if err != nil {
			t.Fatalf("%s: %v", c.rule, err)
		}
		if got != c.want {
			t.Errorf("%s = %#v, want %#v", c.rule, got, c.want)
		}
	}

	// 空值、非时间参数返回错误
	for _, rule := range []string{"DateFormat()", "DateFormat(none, '2006-01-02')", "DateFormat('abc', '2006-01-02')"} {
		if _, err := r.EvaluateString(rule, map[string]any{"none": nil}); err == nil {
			t.Errorf("%s: expected error", rule)
		}
	}
}

// DateDiff 按年算周岁：生日是不足 10 位或负数的秒级时间戳时也能算
func TestDateDiffYearWithShortUnixSeconds(t *testing.T) {
	now := time.Now()
	rule := `Between(DateDiff(Now(), [responses.max_birthday], 'year'), '[25,58]')`
	cases := []struct {
		name string
		ts   int64
		want bool
	}{
		{"24岁", now.AddDate(-25, 0, 1).Unix(), false},
		{"刚满25", now.AddDate(-25, 0, 0).Unix(), true},
		{"40岁", now.AddDate(-40, 0, 0).Unix(), true},
		{"55岁", now.AddDate(-55, 0, 0).Unix(), true},
		{"58岁最后一天", now.AddDate(-59, 0, 1).Unix(), true},
		{"刚满59", now.AddDate(-59, 0, 0).Unix(), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ruleengine.NewEngineLogic().EvaluateString(rule, map[string]any{"responses": map[string]any{"max_birthday": c.ts}})
			if err != nil {
				t.Fatalf("EvaluateString err: %v", err)
			}
			if got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}
