package tooldemo

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/cloudwego/eino-examples/adk/common/tool/graphtool"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
)

type DocQAInput struct {
	FilePath string `json:"file_path" jsonschema:"description=文档路径"`
	Question string `json:"question" jsonschema:"description=要回答的问题"`
}

type DocQAOutput struct {
	Answer string `json:"answer"`
}

func buildDocQAWorkflow() *compose.Workflow[DocQAInput, DocQAOutput] {
	wf := compose.NewWorkflow[DocQAInput, DocQAOutput]()

	// 节点 1：模拟加载文档
	wf.AddLambdaNode("load", compose.InvokableLambda(func(_ context.Context, in DocQAInput) (string, error) {
		return fmt.Sprintf("文档内容(%s): Eino 是 Go 语言的 LLM 应用框架。", in.FilePath), nil
	})).AddInput(compose.START)

	// 节点 2：模拟切分
	wf.AddLambdaNode("chunk", compose.InvokableLambda(func(_ context.Context, doc string) ([]string, error) {
		return strings.Split(doc, "。"), nil
	})).AddInput("load")

	// 节点 3：模拟评分筛选 + 生成答案
	wf.AddLambdaNode("answer", compose.InvokableLambda(func(_ context.Context, chunks []string) (DocQAOutput, error) {
		return DocQAOutput{Answer: chunks[0] + "（基于文档生成）"}, nil
	})).AddInput("chunk")

	return wf
}

/*
简单 Tool 是“单步操作”，Graph Tool 是“管道”。Agent 只需发起一次工具调用，内部多步流程由 Workflow 确定性执行。
*/
func GraphTool() {
	ctx := context.Background()

	wf := buildDocQAWorkflow()
	// 将 Workflow 包装为 Tool
	graphTool, err := graphtool.NewInvokableGraphTool[DocQAInput, DocQAOutput](
		wf,
		"answer_from_document",
		"从指定文档中检索并回答相关问题",
	)
	if err != nil {
		log.Fatal(err)
	}

	// 验证：直接调用
	result, err := graphTool.InvokableRun(ctx, `{"file_path":"intro.txt","question":"Eino 是什么？"}`)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Graph Tool 结果: %s\n", result)

	// 在 Agent 中使用时，将此 tool 加入 ToolsNodeConfig 即可
	_ = tool.BaseTool(graphTool)
}
