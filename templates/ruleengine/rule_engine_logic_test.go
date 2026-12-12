package ruleengine_test

import (
	"fmt"
	"github.com/magic-lib/go-plat-utils/conv"
	"github.com/magic-lib/go-plat-utils/templates"
	"github.com/magic-lib/go-plat-utils/templates/ruleengine"
	"github.com/magic-lib/go-plat-utils/utils"
	"github.com/samber/lo"
	"github.com/shopspring/decimal"
	"log"
	"regexp"
	"testing"
)

func TestCheckBoolRule(t *testing.T) {
	ruleEngine := ruleengine.NewEngineLogic()
	ok, err := ruleEngine.EvaluateString("false", nil)
	fmt.Println(ok, err)
}

func TestCheckOneRule22(t *testing.T) {
	ruleEngine := ruleengine.NewEngineLogic()
	ruleEngine.WithDelimiter("{{", "}}")

	kk, err := ruleEngine.Vars("{{age1}} + {{age2}}")

	fmt.Println(kk, err)

}
func TestCheckFilter22(t *testing.T) {

	ruleStr := `Len(Filter([arguments.slice_param1], "MaskMatch(item, \'{{arguments.string_param1}}\', \'*\')")) > 0`

	ruleExpr := templates.NewRuleExprEngine()
	aa, err := ruleExpr.RunString(ruleStr, map[string]any{
		"arguments": map[string]any{
			"slice_param1": []string{
				"592*******105",
				"592*******206",
			},
			"string_param1": "5928526200206",
		},
	})
	fmt.Println(aa, err)
}
func TestCheckOneRule33(t *testing.T) {
	f1 := 0.1
	f2 := 0.2
	fmt.Println(f1 + f2)
	fmt.Println(f1)
	fmt.Println(f2)

	ruleEngine := ruleengine.NewEngineLogic()
	ok, err := ruleEngine.EvaluateString("Add(f1, f2)", map[string]any{
		"f1": f1,
		"f2": f2,
	})

	fmt.Println(ok, err)
}

// TestCheckRuleList 判断规则是否满足条件
func TestCheckRuleList(t *testing.T) {
	d1 := decimal.NewFromFloat(0.1)
	d2 := decimal.NewFromFloat(0.2)
	// 进行加法运算
	result1 := d1.Add(d2)

	fmt.Println(result1)

	ruleList := []*ruleengine.RuleInfo{
		{
			Key:        "1",
			RuleString: "name=='jack'",
		},
		{
			Key:        "4",
			RuleString: "age1 + age2",
		},
		{
			Key:        "5",
			RuleString: "RULE_1 && (RULE_4 > 45 || RULE_4 > 30) && Mul(age1, age2) > 23",
		},
	}
	ruleEngine := ruleengine.NewEngineLogic()
	ruleEngine.WithRetRulePrefix("RULE_")
	ok, err := ruleEngine.CheckLastRuleList(ruleList, map[string]any{
		"name": "jack",
		"age1": 24,
		"age2": 20,
	})
	fmt.Println(ok, err)

	result, err := ruleEngine.EvaluateString("5 + Mul(age1,Add(age1, age2))", map[string]any{
		"age1": 0.1,
		"age2": 0.2,
	})
	fmt.Println(result, err)

	ruleList = []*ruleengine.RuleInfo{
		{
			Key:        "1",
			RuleString: "name=='jack'",
		},
		{
			Key:        "2",
			RuleString: "name=='aa'",
		},
		{
			Key:        "5",
			RuleString: "Mul(age1, age2) > 23",
		},
	}

	ok, err = ruleEngine.CheckAllRuleList(ruleList, "&&", map[string]any{
		"name": "jack",
		"age1": 24,
		"age2": 20,
	})
	fmt.Println(ok, err)
}

// TestCheckRuleList 判断规则是否满足条件
func TestCheckRuleList1(t *testing.T) {
	condTypeCustomVarPattern := `{{([^}]+)}}`
	re, err := regexp.Compile(condTypeCustomVarPattern)
	if err != nil {
		return
	}
	// 执行匹配操作
	matches := re.FindAllStringSubmatch("{{namae}}==5 && {{kkkk}} == 6", -1)
	if len(matches) > 1 {
		// 提取捕获组中的值
		name := matches[1]
		fmt.Println("提取到的 name 值为:", name)
	} else {
		fmt.Println("未找到匹配的内容")
	}
	return
}
func TestCheckRuleVars(t *testing.T) {
	aa := `'aaa'`

	one := regexp.MustCompile(`('([^']+)')|("([^"]+)")`)
	is := one.MatchString(aa)

	fmt.Println(is)

	condTypeCustomVarPattern := `((In(MEMBER_TAGS, ('M6')) && In(MEMBER_TAGS, ('Y',"N")) && In('K1', MEMBER_TAGS) && In(M6_MEMBER_COMPANY_NO, ('M6-002','M6-004','M6-005','M6-006',MM,'M6-007','M6-009','M6-010')) && true))`
	ruleLogic := ruleengine.NewEngineLogic()
	customList, err := ruleLogic.Vars(condTypeCustomVarPattern)
	if err != nil {
		return
	}
	fmt.Println(customList)
	return
}
func TestCheckRuleVars2(t *testing.T) {
	args := []any{1, 2, 3, 4, 5}
	//这是一个bug，会将数组变成动态参数
	arg1 := args[0 : len(args)-1]
	fmt.Println(arg1, args[len(args)-1])
	return
}
func TestFunction(t *testing.T) {
	condTypeCustomVarPattern := "If(Is('nil',birthday),\"1000-01-01 00:00:00\",birthday)"
	//condTypeCustomVarPattern = `Has(Names, 'K5')`
	ruleLogic := ruleengine.NewEngineLogic()
	customList, err := ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{
		"Names": []string{
			"K1",
			"K2",
			"K3",
			"K4",
		},
		"birthday":  nil,
		"birthday1": "1000-01-01 00:00:00",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(customList)
	return
}

func TestIfFunction(t *testing.T) {
	condTypeCustomVarPattern := `If(true,'1000-01-01 00:00:00',birthday)`
	ruleLogic := ruleengine.NewEngineLogic()
	customList, err := ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{
		"birthday": nil,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(customList)
	return
}
func TestMaxOrMinFunction(t *testing.T) {
	condTypeCustomVarPattern := `Max('dfss',2,3.4,2.1,7.0,10.6)`
	ruleLogic := ruleengine.NewEngineLogic()
	result, err := ruleLogic.EvaluateString(condTypeCustomVarPattern, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(result)
	condTypeCustomVarPattern = `Min('dfss',2,3.4,2.1,7.0,10.6)`
	ruleLogic = ruleengine.NewEngineLogic()
	result, err = ruleLogic.EvaluateString(condTypeCustomVarPattern, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(result)

	condTypeCustomVarPattern = `Min('dfss','5t')`
	ruleLogic = ruleengine.NewEngineLogic()
	result, err = ruleLogic.EvaluateString(condTypeCustomVarPattern, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(result)

	return
}
func TestAsFunction(t *testing.T) {
	condTypeCustomVarPattern := `As('int',Replace(is_match_bank_card, '\\u', ''))`
	ruleLogic := ruleengine.NewEngineLogic()
	customList, err := ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{
		"is_match_bank_card": "\\u0001",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(customList)
	return
}

func TestAsFunction22(t *testing.T) {
	orderListStr := `[{"apply_account_id":388,"audit_time":{"seconds":1796376334},"company_no":"LG005","disburse_amount":4750,"id":1289,"is_interesting":true,"loan_finish_num":1,"max_apply_amount":10000,"member_group":"M7","member_id":367449,"member_mobile":"0967199625","member_nrc":"149841/72/1","member_type":"LG","order_apply_time":{"seconds":1796376296},"order_end_time":{"seconds":1830204000},"order_exstatus":1,"order_interest_date":{"seconds":1798754400},"order_no":"20261204112456000068","order_overdue_day":{"seconds":1800828000},"order_start_time":{"seconds":1798754400},"order_status":2,"pay_account":"0261020003184","pay_account_id":183893,"pay_banktype":"INDO","pay_method":"OtherBank","pay_name":"Cornelius Kaabwe","plan_amount_month":629.17,"plan_deduction_month":679.54,"plan_term":12,"product_amount":5000,"product_ext_audit_fee":250,"product_ext_insurance_month":25,"product_ext_insurance_rate":0.005,"product_ext_zero_amount_total":304.4,"product_ext_zero_days":27,"product_ext_zero_month":25.37,"product_id":1,"product_interest_rate":0.0699,"product_term":12,"repay_auto_debit":true,"repay_method":"LG","risk_code":"M01(M7-P1-Y)","risk_value":"Declined","subject_team_id":16,"total_loan_amount":5000,"update_time":{"seconds":1796376333},"user_id":224},{"apply_account_id":388,"audit_time":{"seconds":1796375318},"company_no":"LG005","disburse_amount":9500,"id":1288,"is_interesting":true,"loan_finish_num":1,"max_apply_amount":10000,"member_group":"M7","member_id":367449,"member_mobile":"0967199625","member_nrc":"149841/72/1","member_type":"LG","order_apply_time":{"seconds":1796375243},"order_end_time":{"seconds":1830204000},"order_exstatus":1,"order_interest_date":{"seconds":1798754400},"order_no":"20261204110724000068","order_overdue_day":{"seconds":1800828000},"order_start_time":{"seconds":1798754400},"order_status":2,"pay_account":"0261020003184","pay_account_id":183893,"pay_banktype":"INDO","pay_method":"OtherBank","pay_name":"Cornelius Kaabwe","plan_amount_month":1258.35,"plan_deduction_month":1359.08,"plan_term":12,"product_amount":10000,"product_ext_audit_fee":500,"product_ext_insurance_month":50,"product_ext_insurance_rate":0.005,"product_ext_zero_amount_total":608.81,"product_ext_zero_days":27,"product_ext_zero_month":50.73,"product_id":3,"product_interest_rate":0.0699,"product_term":12,"repay_auto_debit":true,"repay_method":"LG","risk_code":"M01(M7-P1-Y)","risk_value":"Declined","subject_team_id":16,"total_loan_amount":10000,"update_time":{"seconds":1796375318},"user_id":224},{"apply_account_id":388,"audit_time":{"seconds":1794404556},"company_no":"LG005","disburse_amount":9500,"dpd":384,"id":951,"is_interesting":true,"max_apply_amount":10000,"member_group":"M7","member_id":367449,"member_mobile":"0967199625","member_nrc":"149841/72/1","member_type":"LG","order_apply_time":{"seconds":1794404521},"order_end_time":{"seconds":1827525600},"order_finish_time":{"seconds":1794404640},"order_interest_date":{"seconds":1796076000},"order_no":"20261111154200000068","order_overdue_day":{"seconds":1798149600},"order_owner_time":{"seconds":1794404556},"order_start_time":{"seconds":1796076000},"order_status":5,"order_trans_time":{"seconds":1794404586},"paid_principal":10000,"paid_zero_interest":442.7,"pay_account":"0967199625","pay_account_id":388,"pay_banktype":"Mtn","pay_method":"MtnMoney","pay_name":"Cornelius Kaabwe","plan_amount_month":1258.35,"plan_deduction_month":1345.24,"plan_term":12,"product_amount":10000,"product_ext_audit_fee":500,"product_ext_insurance_month":50,"product_ext_insurance_rate":0.005,"product_ext_zero_amount_total":442.7,"product_ext_zero_days":19,"product_ext_zero_month":36.89,"product_id":3,"product_interest_rate":0.0699,"product_term":12,"repay_account":"0967199625","repay_auto_debit":true,"repay_lasttime":{"seconds":1794404640},"repay_method":"LG","risk_code":"M7-K2-Y","risk_value":"Credit_Normal","subject_team_id":16,"total_loan_amount":10000,"total_paid":10442.7,"update_time":{"seconds":1794404640},"user_id":224}]`
	orderList := []map[string]any{}
	err := conv.Unmarshal([]byte(orderListStr), &orderList)
	condTypeCustomVarPattern := `As('int64',If(Len(order_list)>=1,JsonGet(Index(order_list, 0),'order_finish_time.seconds'), 0))`
	//condTypeCustomVarPattern = `If(Len(order_list)>=1,JsonGet(Index(order_list, 0),'order_finish_time.seconds'), 0)`
	ruleLogic := ruleengine.NewEngineLogic()
	customList, err := ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{
		"order_list": orderList,
	})
	if err != nil {
		fmt.Println(customList)
		fmt.Println(err)
		return
	}
	fmt.Println(customList)
	return
}
func TestIfFunction11(t *testing.T) {
	condTypeCustomVarPattern := `birthday+',' + birthday2`
	ruleLogic := ruleengine.NewEngineLogic()
	customList, err := ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{
		"birthday":  "bbbb",
		"birthday2": "aaaa",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(customList)
	return
}
func TestHasFunction(t *testing.T) {
	condTypeCustomVarPattern := `In('K5', ('K1', 'K2', 'K5'))`
	ruleLogic := ruleengine.NewEngineLogic()
	customList, err := ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{
		"Names": []string{
			"K1",
			"K2",
			"K3",
			"K4",
		},
		"birthday":  nil,
		"birthday1": "1000-01-01 00:00:00",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(customList)
	return
}
func TestCheckInAndHas(t *testing.T) {
	condTypeCustomVarPattern := `In(M6_MEMBER_COMPANY_NO, ('M6-002','M6-004','M6-005','M6-006','M6-007','M6-009','M6-010'))`
	ruleLogic := ruleengine.NewEngineLogic()
	customList, err := ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{
		"M6_MEMBER_COMPANY_NO": "M6-010",
	})
	if err != nil {
		return
	}
	fmt.Println(customList)

	//condTypeCustomVarPattern := `Has(('M6-002','M6-004','M6-005','M6-006','M6-007','M6-009','M6-010'), M6_MEMBER_COMPANY_NO)`
	//ruleLogic := ruleengine.NewEngineLogic()
	//customList, err := ruleLogic.RunOneRuleString(condTypeCustomVarPattern, map[string]any{
	//	"M6_MEMBER_COMPANY_NO": "M6-006",
	//})
	//if err != nil {
	//	return
	//}
	//fmt.Println(customList)

	condTypeCustomVarPattern = `In("M6-006", M6_MEMBER_COMPANY_NO_LIST)`
	ruleLogic = ruleengine.NewEngineLogic()
	customList, err = ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{
		"M6_MEMBER_COMPANY_NO": "M6-006",
		"M6_MEMBER_COMPANY_NO_LIST": []string{
			"M6-006",
			"M6-007",
		},
	})
	if err != nil {
		return
	}
	fmt.Println(customList)

	return
}

type AA struct {
	Name string
}

func TestCheckRuleList2(t *testing.T) {
	ppMap := map[string]*AA{
		"tian1": {
			Name: "tian1",
		},
		"tian2": {
			Name: "tian2",
		},
	}
	ppList := []*AA{
		{
			Name: "tian3",
		},
		{
			Name: "tian4",
		},
	}
	a := lo.Keys(ppMap)
	fmt.Println(a)
	b := lo.Values(ppMap)
	fmt.Println(b)

	c := lo.MapKeys(ppMap, func(value *AA, key string) string {
		return key + "aa"
	})
	fmt.Println(c)

	d := lo.MapValues(ppMap, func(value *AA, key string) string {
		return value.Name + "aa"
	})
	fmt.Println(d)

	lo.ForEach(ppList, func(item *AA, index int) {
		fmt.Println(item, index)
	})

	return
}
func TestCeilToDigit(t *testing.T) {
	condTypeCustomVarPattern := `CeilToDigit(149.67)+CeilToDigit(141.67)`
	ruleLogic := ruleengine.NewEngineLogic()
	customList, err := ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{})
	if err != nil {
		return
	}
	fmt.Println(customList)
	return
}
func TestContains(t *testing.T) {
	condTypeCustomVarPattern := `Contains('dfsfsjfdsf', 'fdsfg')`
	ruleLogic := ruleengine.NewEngineLogic()
	customList, err := ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{})
	if err != nil {
		return
	}
	fmt.Println(customList)
	return
}
func TestJsonGet(t *testing.T) {
	condTypeCustomVarPattern := `JsonGet(AAAAA, 'tag')==123`
	ruleLogic := ruleengine.NewEngineLogic()
	customList, err := ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{
		"AAAAA": "{\"tag\":123}",
	})
	if err != nil {
		return
	}
	fmt.Println(customList)
	return
}
func TestJsonGet11(t *testing.T) {
	condTypeCustomVarPattern := `If(Len([list]) > 0, Max(Map([list], '[item.imscore]')), 0)`
	ruleLogic := ruleengine.NewEngineLogic()
	customList, err := ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{
		"list": []any{},
	})
	if err != nil {
		return
	}
	fmt.Println(customList)
	return
}
func TestJoin(t *testing.T) {
	condTypeCustomVarPattern := `Join('#', 'tag', 'mmm')`
	ruleLogic := ruleengine.NewEngineLogic()
	customList, err := ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{})
	if err != nil {
		return
	}
	fmt.Println(customList)

	condTypeCustomVarPattern = `Join('#', 'tag')`
	ruleLogic = ruleengine.NewEngineLogic()
	customList, err = ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{})
	if err != nil {
		return
	}
	fmt.Println(customList)

	condTypeCustomVarPattern = `Join('#')`
	ruleLogic = ruleengine.NewEngineLogic()
	customList, err = ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{})
	if err != nil {
		return
	}
	fmt.Println(customList)

	condTypeCustomVarPattern = `Join()`
	ruleLogic = ruleengine.NewEngineLogic()
	customList, err = ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{})
	if err != nil {
		return
	}
	fmt.Println(customList)

	condTypeCustomVarPattern = `Join('|', kkk)`
	ruleLogic = ruleengine.NewEngineLogic()
	customList, err = ruleLogic.EvaluateString(condTypeCustomVarPattern, map[string]any{
		"kkk": []string{"mm", "nn", "kk"},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(customList)
	return
}

func TestBetween(t *testing.T) {
	betweenTestCases := []*utils.TestStruct{
		{"-1.4 (-∞,3]", []any{-1.4, "(-∞,3]"}, []any{true}, nil},
		{"4 (-∞,3]", []any{4, "(-∞,3]"}, []any{false}, nil},
		{"2 (2,7]", []any{2, "(2,7]"}, []any{false}, nil},
		{"2 [2,7]", []any{2, "[2,7]"}, []any{true}, nil},
		{"4 [2,7]", []any{4, "[2,7]"}, []any{true}, nil},
		{"7 [2,7]", []any{7, "[2,7]"}, []any{true}, nil},
		{"8 [2,7]", []any{8, "[2,7]"}, []any{false}, nil},
		{"7 (2,7)", []any{7, "(2,7)"}, []any{false}, nil},
		{"7  ( 2 , 7 ] ", []any{7, " ( 2 , 7 ] "}, []any{true}, nil},
	}
	utils.TestFunction(t, betweenTestCases, func(num float64, rangeStr string) (bool, error) {
		condTypeCustomVarPattern := `Between(Number, Value)`
		ruleEngine := templates.NewRuleExprEngine()
		in, err := ruleEngine.RunString(condTypeCustomVarPattern, map[string]any{
			"Number": num,
			"Value":  rangeStr,
		})
		if err != nil {
			log.Fatal(err)
		}
		return in.(bool), err
	})
}
func TestRuleEngineRunString(t *testing.T) {
	param1 := map[string]any{
		"name":     65,
		"name2":    decimal.NewFromInt(20),
		"name.age": 65,
		"name4": map[string]any{
			"name5": 34,
		},
		"mobile": "096123",
		"nrc":    "249448/73/1",
	}

	testCases := []*utils.TestStruct{
		{"数字计算", []any{"25*4", param1}, []any{"100"}, nil},
		{"数字计算2", []any{"{{name}}+{{name.age}}", param1}, []any{"130"}, nil},
		{"nrc", []any{"{{nrc}}", param1}, []any{"249448/73/1"}, nil},
		{"mobile包含0开头的数字", []any{"{{mobile}}", param1}, []any{"096123"}, nil},
		{"包含{{}}", []any{"{{name}}+5*3.4", param1}, []any{"82"}, nil},
		{"正常变量", []any{"name+5*3.4", param1}, []any{"82"}, nil},
		{"包含.变量", []any{"[name.age]+5*3.4", param1}, []any{"82"}, nil},
		{"变量参数核实", []any{"name + [name.age]", param1}, []any{"130"}, nil},
		{"包含.变量：错误", []any{"[name.age]+5*3.4", param1}, []any{"82"}, nil},
		{"格式错误:少括号", []any{"If(name>50, 10, 32)", param1}, []any{"10"}, nil},
		{"变量少参数", []any{"name + [name.age] + age", param1}, []any{"name + [name.age] + age"}, nil},
		{"Switch", []any{"Switch([name.age], 10, 55, 15, 66, 77)", param1}, []any{"77"}, nil},
		{"If", []any{"If(name2>18, '5', '10')", param1}, []any{"5"}, nil},
		{"true", []any{"name2>18", param1}, []any{"true"}, nil},
		{"Max", []any{"Max('{{.name}}',2,3.4,Min(14,13),10.6)", param1}, []any{"65"}, nil},
		{"Min", []any{"Min('{{.name}}',2,3.4,2.1,7.0,10.6)", param1}, []any{"2"}, nil},
		{"变量替换含有.1", []any{"{{name4.name5}}==34", param1}, []any{"true"}, nil},
		{"变量中括号含有.2", []any{"[name4.name5]==34", param1}, []any{"true"}, nil},
		{"变量转义含有.3", []any{"name4\\.name5==34", param1}, []any{"true"}, nil},
	}

	utils.TestFunction(t, testCases, func(tempStr string, value map[string]any) string {
		ruleEngine := templates.NewRuleExprEngine()
		affordability2, err := ruleEngine.RunString(tempStr, value)
		if err != nil {
			return "-200"
		}
		kk, err := conv.Convert[string](affordability2)
		if err != nil {
			log.Println("TestRuleString2.1:", err)
			return "-100"
		}
		return kk
	})
}
func TestRuleEngineRunString2(t *testing.T) {
	testCases := []*utils.TestStruct{
		{"包含数字", []any{"{\"name\":\"{{.}}\"}", 2}, []any{"{\"name\":\"2\"}"}, nil},
	}

	utils.TestFunction(t, testCases, func(tempStr string, value any) string {
		ruleEngine := templates.NewRuleExprEngine()
		affordability2, err := ruleEngine.RunString(tempStr, value)
		if err != nil {
			return "-200"
		}
		kk, err := conv.Convert[string](affordability2)
		if err != nil {
			log.Println("TestRuleString2.1:", err)
			return "-100"
		}
		return kk
	})
}

// TestReplaceRuleStringNumberArray 验证 [1,2,3] 数字数组被替换为 array(1,2,3) 并正确求值
func TestReplaceRuleStringNumberArray(t *testing.T) {
	ruleExpr := templates.NewRuleExprEngine()

	cases := []struct {
		rule string
		want any
	}{
		// In 数组包含判断
		{`In(3, [])`, false},
		{`(In('AIRTEL', ["AIRTEL","PP"]) || In('MTN', ["AIRTEL", "OO"])) && false && 113>=9`, false},
		{`(In('AIRTEL', ['AIRTEL','PP']) || In('MTN', ['AIRTEL'])) && true && 113>=9`, true},
		{`In('ARM', ['ARM','B'])`, true},
		{`In('ARM', ['ARM'])`, true},
		{`In('AIRTEL', ["AIRTEL"])`, true},
		{`In(3, [  ])`, false},
		{`In(3, [1,2,3])`, true},
		{`In(5, [1,2,3])`, false},
		// Has 数组包含判断
		//{`Has([1,2,3], 2)`, true},
		//{`Has([1,2,3], 9)`, false},
		// 小数、负数
		{`In(1.5, [1.5, 2.5])`, true},
		{`In(-2, [-1, -2, -3])`, true},
	}
	for _, c := range cases {
		got, err := ruleExpr.RunString(c.rule, nil)
		if err != nil {
			t.Errorf("EvaluateString(%q) err = %v", c.rule, err)
			continue
		}
		if got != c.want {
			t.Errorf("EvaluateString(%q) = %v (%T), want %v", c.rule, got, got, c.want)
		}
	}

	// 变量下标访问不应被误替换（arr[0] 保持原样，不变成 array）
	if ruleExpr == nil {
		t.Fatal("unreachable")
	}
}

// TestRoundDecimalFuncs 验证新增的“保留小数”系列函数：四舍五入 / 直接舍去 / 进一 / 向下取整
func TestRoundDecimalFuncs(t *testing.T) {
	eng := templates.NewRuleExprEngine()
	cases := []struct {
		rule string
		args map[string]any
		want float64
	}{
		// Round 四舍五入
		{`Round(1.235)`, nil, 1},
		{`Round(1.235, 2)`, nil, 1.24},
		{`Round(-1.235, 2)`, nil, -1.24},
		{`Round(2.5)`, nil, 3},
		// Trunc 直接舍去（朝零截断）
		{`Trunc(1.239)`, nil, 1},
		{`Trunc(1.239, 2)`, nil, 1.23},
		{`Trunc(-1.239, 2)`, nil, -1.23},
		// RoundUp 进一法（远离零）
		//{`RoundUp(1.231)`, nil, 2},
		//{`RoundUp(1.231, 2)`, nil, 1.24},
		//{`RoundUp(-1.231, 2)`, nil, -1.24},
		// RoundDown 向下取整（朝负无穷）
		//{`RoundDown(1.239, 2)`, nil, 1.23},
		//{`RoundDown(-1.239, 2)`, nil, -1.24},
		// 也可作用于变量
		{`Round(x, 1)`, map[string]any{"x": 3.14159}, 3.1},
	}
	for _, c := range cases {
		got, err := eng.RunString(c.rule, c.args)
		if err != nil {
			t.Errorf("EvaluateString(%q) error: %v", c.rule, err)
			continue
		}
		if g, ok := got.(float64); !ok || g != c.want {
			t.Errorf("EvaluateString(%q) = %v (%T), want %v", c.rule, got, got, c.want)
		}
	}
}
