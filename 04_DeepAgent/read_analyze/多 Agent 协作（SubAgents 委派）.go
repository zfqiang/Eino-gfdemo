package readanalyze

import (
	"context"
	"eino-dfdemo/pkg"
	"log"

	localbk "github.com/cloudwego/eino-ext/adk/backend/local"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/deep"
)

/*
DeepAgent 的 SubAgents 字段绑定到内置 task 工具。主 Agent 可以把子任务委派给专门的子 Agent，子 Agent 的上下文与主 Agent 隔离，中间步骤不会污染主 Agent 的推理上下文。
*/
func MultiAgentCollaboration() {
	ctx := context.Background()

	cm := pkg.GetBaiLianLLM(ctx)

	backend, err := localbk.NewBackend(ctx, &localbk.Config{})
	if err != nil {
		log.Fatalf("create backend: %v", err)
	}

	// 子 Agent 1：专门做文件搜索
	searchAgent, err := deep.New(ctx, &deep.Config{
		Name:              "SearchAgent",
		Description:       "专门搜索文件和内容",
		ChatModel:         cm,
		Backend:           backend,
		StreamingShell:    backend,
		WithoutWriteTodos: true, // 子 Agent 不需要规划工具
	})
	if err != nil {
		log.Fatalf("create search agent: %v", err)
	}

	// 子 Agent 2：专门做代码分析
	analyzeAgent, err := deep.New(ctx, &deep.Config{
		Name:              "CodeAgent",
		Description:       "专门分析 Go 代码结构和问题",
		ChatModel:         cm,
		Backend:           backend,
		StreamingShell:    backend,
		WithoutWriteTodos: true, // 子 Agent 不需要规划工具
	})
	if err != nil {
		log.Fatalf("create analyze agent: %v", err)
	}

	// 主 Agent：协调者
	mainAgent, err := deep.New(ctx, &deep.Config{
		Name:           "Coordinator",
		Description:    "协调子 Agent 完成复杂任务",
		ChatModel:      cm,
		Backend:        backend,
		StreamingShell: backend,
		SubAgents:      []adk.Agent{searchAgent, analyzeAgent},
		MaxIteration:   10,
	})
	if err != nil {
		log.Fatalf("create main agent: %v", err)
	}

	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent: mainAgent,
	})
	iter := runner.Query(ctx,
		"先搜索当前目录下所有 .go 文件，然后分析其中是否有未使用的 import")

	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			log.Fatalf("query: %v", event.Err)
		}
		if event.Output != nil && event.Output.MessageOutput != nil {
			msg, _ := event.Output.MessageOutput.GetMessage()
			log.Printf("output: %s", msg.Content)
		}
	}
}
