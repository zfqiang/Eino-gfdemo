package readanalyze

import (
	"context"
	"eino-dfdemo/pkg"
	"log"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/deep"
)

func SimpleDeepAgent() {
	ctx := context.Background()

	cm := pkg.GetBaiLianLLM(ctx)

	// Agent 会调用 write_todos 生成三步计划，然后逐步回答。
	// 没有文件系统权限，只做纯推理。
	agent, err := deep.New(ctx, &deep.Config{
		Name:      "SimpleDeepAgent",
		ChatModel: cm,
	})

	if err != nil {
		log.Fatalf("create agent: %v", err)
	}

	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent: agent,
	})
	iter := runner.Query(ctx, "用三步解释什么是 ReAct 模式")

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
