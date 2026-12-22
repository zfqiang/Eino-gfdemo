package tooldemo

import (
	"context"
	"eino-dfdemo/pkg"
	"fmt"
	"log"

	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

// 参数结构体：tag 即参数描述 jsonschema tag 同时承担了参数描述和约束声明，模型据此生成调用参数
type WeatherParams struct {
	City string `json:"city" jsonschema:"description=城市名称，如北京、上海"`
}

// 处理函数
func getWeather(ctx context.Context, params WeatherParams) (string, error) {
	return fmt.Sprintf(`{"city":"%s","weather":"晴","temperature":22}`, params.City), nil
}

func simpleTool() {
	ctx := context.Background()

	// 用 InferTool 创建工具：名称 + 描述 + 处理函数
	weatherTool, err := utils.InferTool(
		"get_weather",
		"查询指定城市的天气信息",
		getWeather,
	)
	if err != nil {
		log.Fatalf("create weather tool: %v", err)
	}

	cm := pkg.GetBaiLianLLM(ctx)

	// 将工具绑定到模型
	toolInfo, err := weatherTool.Info(ctx)
	if err != nil {
		log.Fatalf("get weather tool info: %v", err)
	}
	cmWithTools, err := cm.WithTools([]*schema.ToolInfo{toolInfo})
	if err != nil {
		log.Fatal(err)
	}

	// 调用模型，模型会决定是否调用工具
	resp, err := cmWithTools.Generate(ctx, []*schema.Message{
		schema.UserMessage("北京今天天气怎么样？"),
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("模型响应: %s\n", resp.Content)
	if len(resp.ToolCalls) > 0 {
		fmt.Printf("模型决定调用工具: %s\n", resp.ToolCalls[0].Function.Name)
	}
}
