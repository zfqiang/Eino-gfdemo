package tooldemo

import (
	"context"
	"eino-dfdemo/pkg"
	"encoding/json"
	"fmt"
	"log"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type CalculatorTool struct{}

// Info 返回工具元信息
func (c *CalculatorTool) Info(_ context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "calculator",
		Desc: "执行两个整数的加、减、乘、除运算",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"a": {
				Type:     schema.Integer,
				Desc:     "第一个操作数",
				Required: true,
			},
			"b": {
				Type:     schema.Integer,
				Desc:     "第二个操作数",
				Required: true,
			},
			"op": {
				Type:     schema.String,
				Desc:     "运算符: add, sub, mul, div",
				Required: true,
				Enum:     []string{"add", "sub", "mul", "div"},
			},
		}),
	}, nil
}

// InvokableRun 接收 JSON 字符串，返回字符串结果
func (c *CalculatorTool) InvokableRun(_ context.Context, argumentsInJSON string, _ ...tool.Option) (string, error) {
	var params struct {
		A  int    `json:"a"`
		B  int    `json:"b"`
		Op string `json:"op"`
	}
	if err := json.Unmarshal([]byte(argumentsInJSON), &params); err != nil {
		return "", fmt.Errorf("参数解析失败: %w", err)
	}

	var result int
	switch params.Op {
	case "add":
		result = params.A + params.B
	case "sub":
		result = params.A - params.B
	case "mul":
		result = params.A * params.B
	case "div":
		if params.B == 0 {
			return "", fmt.Errorf("除数不能为 0")
		}
		result = params.A / params.B
	default:
		return "", fmt.Errorf("不支持的运算符: %s", params.Op)
	}

	return fmt.Sprintf(`{"result":%d}`, result), nil
}

func ManualInvokableTool() {
	ctx := context.Background()

	calcTool := &CalculatorTool{}

	cm := pkg.GetBaiLianLLM(ctx)

	toolInfo, _ := calcTool.Info(ctx)
	cmWithTools, _ := cm.WithTools([]*schema.ToolInfo{toolInfo})

	resp, err := cmWithTools.Generate(ctx, []*schema.Message{
		schema.UserMessage("计算 12 乘以 7 等于多少？"),
	})
	if err != nil {
		log.Fatal(err)
	}

	if len(resp.ToolCalls) > 0 {
		// 模拟 ToolsNode 执行：实际 Agent 中由框架自动完成
		tc := resp.ToolCalls[0]
		result, err := calcTool.InvokableRun(ctx, tc.Function.Arguments)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("工具执行结果: %s\n", result)
	}
}
