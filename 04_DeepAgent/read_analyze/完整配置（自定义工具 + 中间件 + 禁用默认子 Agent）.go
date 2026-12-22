package readanalyze

import (
	"context"
	"eino-dfdemo/pkg"
	"fmt"
	"log"

	localbk "github.com/cloudwego/eino-ext/adk/backend/local"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/deep"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
)

func FullConfiguration() {
	ctx := context.Background()

	cm := pkg.GetBaiLianLLM(ctx)

	backend, err := localbk.NewBackend(ctx, &localbk.Config{})
	if err != nil {
		log.Fatalf("create backend: %v", err)
	}

	// 自定义工具（示例：一个简单的 HTTP 请求工具，此处省略具体实现）
	// 实际使用时替换为你的 tool.InvokableTool
	var customTool tool.InvokableTool

	agent, err := deep.New(ctx, &deep.Config{
		Name:           "ProductionDeepAgent",
		Description:    "生产级 DeepAgent 配置示例",
		ChatModel:      cm,
		Backend:        backend,
		StreamingShell: backend,
		MaxIteration:   100,
		// 关闭默认的 general-purpose 子 Agent，只保留自定义子 Agent
		WithoutGeneralSubAgent: true,
		// 禁用 write_todos（如果任务简单，规划反而是负担）
		WithoutWriteTodos: false,
		// 自定义工具（与自动注册的文件工具共存）
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{customTool},
			},
		},
		// 中间件（示例：日志/重试/审批，需自行实现 adk.AgentMiddleware）
		// Middlewares: []adk.AgentMiddleware{myLoggingMiddleware},
	})
	if err != nil {
		log.Fatal(err)
	}

	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent})
	iter := runner.Query(ctx, "执行你的复杂任务")

	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			log.Fatal(event.Err)
		}
		if event.Output != nil && event.Output.MessageOutput != nil {
			msg, _ := event.Output.MessageOutput.GetMessage()
			fmt.Printf("[%s] %s\n", event.AgentName, msg.Content)
		}
	}

}
