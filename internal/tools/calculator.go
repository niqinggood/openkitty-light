package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"strconv"
	"strings"

	"github.com/openkitty-project/openkitty-light/internal/agent"
)

type Calculator struct{}

func NewCalculator() *Calculator { return &Calculator{} }

func (c *Calculator) Spec() agent.ToolSpec {
	return agent.ToolSpec{
		Name:        "calculator",
		Description: "安全计算数学表达式 / Safely evaluate arithmetic. Supports +, -, *, /, %, and parentheses.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"expression": map[string]any{
					"type":        "string",
					"description": "数学表达式，例如 (12.5+7.5)*3；convert percentages to division by 100",
				},
			},
			"required": []string{"expression"},
		},
	}
}

func (c *Calculator) Run(ctx context.Context, arguments map[string]any) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	expression := stringArgument(arguments, "expression")
	if expression == "" {
		return "", fmt.Errorf("expression is required")
	}
	if len([]rune(expression)) > 200 {
		return "", fmt.Errorf("expression is too long (max 200 characters)")
	}
	parsed, err := parser.ParseExpr(expression)
	if err != nil {
		return "", fmt.Errorf("invalid expression: %w", err)
	}
	result, err := evaluate(parsed, 0)
	if err != nil {
		return "", err
	}
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return "", fmt.Errorf("result is not finite")
	}
	payload := map[string]any{
		"expression": expression,
		"result":     result,
		"formatted":  strconv.FormatFloat(result, 'f', -1, 64),
	}
	body, _ := json.Marshal(payload)
	return string(body), nil
}

func evaluate(expression ast.Expr, depth int) (float64, error) {
	if depth > 32 {
		return 0, fmt.Errorf("expression is too deeply nested")
	}
	switch value := expression.(type) {
	case *ast.ParenExpr:
		return evaluate(value.X, depth+1)
	case *ast.BasicLit:
		if value.Kind != token.INT && value.Kind != token.FLOAT {
			return 0, fmt.Errorf("only decimal numbers are allowed")
		}
		number := strings.ReplaceAll(value.Value, "_", "")
		parsed, err := strconv.ParseFloat(number, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid number %q", value.Value)
		}
		return parsed, nil
	case *ast.UnaryExpr:
		number, err := evaluate(value.X, depth+1)
		if err != nil {
			return 0, err
		}
		switch value.Op {
		case token.ADD:
			return number, nil
		case token.SUB:
			return -number, nil
		default:
			return 0, fmt.Errorf("operator %q is not allowed", value.Op)
		}
	case *ast.BinaryExpr:
		left, err := evaluate(value.X, depth+1)
		if err != nil {
			return 0, err
		}
		right, err := evaluate(value.Y, depth+1)
		if err != nil {
			return 0, err
		}
		switch value.Op {
		case token.ADD:
			return left + right, nil
		case token.SUB:
			return left - right, nil
		case token.MUL:
			return left * right, nil
		case token.QUO:
			if right == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			return left / right, nil
		case token.REM:
			if right == 0 {
				return 0, fmt.Errorf("remainder by zero")
			}
			return math.Mod(left, right), nil
		default:
			return 0, fmt.Errorf("operator %q is not allowed", value.Op)
		}
	default:
		return 0, fmt.Errorf("expression element %T is not allowed", expression)
	}
}
