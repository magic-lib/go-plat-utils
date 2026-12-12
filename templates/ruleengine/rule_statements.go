package ruleengine

import (
	"fmt"
	"regexp"
	"strings"
)

// 本文件实现「一条规则里定义变量」：规则用分号分成多句，句子写成 name = 表达式 时，
// 把表达式的结果存到变量 name，后面的句子可以直接使用；最后一句的值就是整条规则的结果。
//
//	days = FloorToDigit(1, DateDiff(Now(), reg_date, 'day')); days >= 30
//
// 约定：
//  1. 引号里的分号不算分句，例如 JavaScript('a; b') 不会被拆开；结尾多余的分号、空句子忽略；
//  2. 变量名只能用字母、数字、下划线，不能以数字开头；不能和已注册的函数、true/false/nil 等关键字重名；
//  3. 变量和入参重名时，赋值之后的句子用的是规则里的变量（同函数里的局部变量覆盖外部参数），
//     赋值之前的句子、以及赋值句右边的表达式，用的仍是原来的入参，如 score = score + 1；
//  4. 同一条规则里定义过的变量可以再次赋值（如 x = x + 1）；
//  5. 不会修改调用方传入的参数 map。

// ruleAssignRe 匹配赋值句的开头：变量名 + 单个 '='（排除 ==）
var ruleAssignRe = regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=(?:[^=]|$)`)

// ruleReservedNames 不能作为变量名的关键字（不区分大小写）
var ruleReservedNames = map[string]struct{}{
	"true": {}, "false": {}, "nil": {}, "null": {}, "in": {},
}

// ruleStatement 规则里的一句
type ruleStatement struct {
	varName string // 赋值句的变量名，非赋值句为空
	expr    string // 要计算的表达式
	raw     string // 原句，用于报错
}

// splitRuleStatements 把规则按引号外的分号拆成多句。
// 只有一句且不是赋值句时返回 false，调用方按原来的单条规则处理。
func splitRuleStatements(ruleString string) ([]ruleStatement, bool) {
	if !strings.Contains(ruleString, ";") && !ruleAssignRe.MatchString(ruleString) {
		return nil, false
	}

	var parts []string
	var quote byte
	start := 0
	for i := 0; i < len(ruleString); i++ {
		c := ruleString[i]
		if quote != 0 {
			if c == '\\' && i+1 < len(ruleString) {
				i++
			} else if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case ';':
			parts = append(parts, ruleString[start:i])
			start = i + 1
		}
	}
	parts = append(parts, ruleString[start:])

	statements := make([]ruleStatement, 0, len(parts))
	for _, part := range parts {
		raw := strings.TrimSpace(part)
		if raw == "" {
			continue
		}
		stmt := ruleStatement{expr: raw, raw: raw}
		if m := ruleAssignRe.FindStringSubmatchIndex(raw); m != nil {
			stmt.varName = raw[m[2]:m[3]]
			eqIndex := strings.Index(raw[m[3]:], "=") + m[3]
			stmt.expr = strings.TrimSpace(raw[eqIndex+1:])
		}
		statements = append(statements, stmt)
	}

	if len(statements) == 1 && statements[0].varName == "" {
		return nil, false
	}
	return statements, true
}

// checkRuleVarName 检查变量名是否可用
func (r *EngineLogic) checkRuleVarName(name string) error {
	if _, ok := ruleReservedNames[strings.ToLower(name)]; ok {
		return fmt.Errorf("变量名 %s 是关键字，不能使用", name)
	}
	if _, ok := r.functions[name]; ok {
		return fmt.Errorf("变量名 %s 和函数重名，不能使用", name)
	}
	return nil
}

// runRuleStatements 依次执行多句规则，返回最后一句的结果
func (r *EngineLogic) runRuleStatements(statements []ruleStatement, parameters map[string]any) (any, error) {
	scope := make(map[string]any, len(parameters)+len(statements))
	for key, val := range parameters {
		scope[key] = val
	}

	var retVal any
	for i, stmt := range statements {
		if stmt.varName != "" {
			if err := r.checkRuleVarName(stmt.varName); err != nil {
				return nil, fmt.Errorf("第%d句「%s」: %w", i+1, stmt.raw, err)
			}
			if stmt.expr == "" {
				return nil, fmt.Errorf("第%d句「%s」: 赋值缺少表达式", i+1, stmt.raw)
			}
		}
		val, err := r.runOneRuleString(stmt.expr, scope)
		if err != nil {
			return nil, fmt.Errorf("第%d句「%s」执行失败: %w", i+1, stmt.raw, err)
		}
		if stmt.varName != "" {
			scope[stmt.varName] = val
		}
		retVal = val
	}
	return retVal, nil
}

// ruleStatementsVars 返回多句规则需要外部传入的变量：规则里定义的变量，在定义之后的句子里不算外部变量；
// 定义之前就用到的同名变量（如 score = score + 1 右边的 score）仍算外部传入
func (r *EngineLogic) ruleStatementsVars(statements []ruleStatement) ([]string, error) {
	localVars := make(map[string]struct{})
	varList := make([]string, 0)
	seen := make(map[string]struct{})
	for i, stmt := range statements {
		oneVars, err := r.Vars(stmt.expr)
		if err != nil {
			return nil, fmt.Errorf("第%d句「%s」: %w", i+1, stmt.raw, err)
		}
		for _, one := range oneVars {
			if _, ok := localVars[one]; ok {
				continue
			}
			if _, ok := seen[one]; ok {
				continue
			}
			seen[one] = struct{}{}
			varList = append(varList, one)
		}
		if stmt.varName != "" {
			localVars[stmt.varName] = struct{}{}
		}
	}
	return varList, nil
}
