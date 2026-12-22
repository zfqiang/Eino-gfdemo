package tooldemo

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

type ImageSearchInput struct {
	Query string `json:"query" jsonschema:"description=图片搜索关键词"`
}

// 返回 *schema.ToolResult，可包含多模态内容
func searchImages(_ context.Context, input *ImageSearchInput) (*schema.ToolResult, error) {
	imageURL := "https://example.com/result.png"
	return &schema.ToolResult{
		Parts: []schema.ToolOutputPart{
			{
				Type: schema.ToolPartTypeText,
				Text: fmt.Sprintf("找到与「%s」相关的图片", input.Query),
			},
			{
				Type: schema.ToolPartTypeImage,
				Image: &schema.ToolOutputImage{
					MessagePartCommon: schema.MessagePartCommon{
						URL: &imageURL,
					},
				},
			},
		},
	}, nil
}

/*
适用场景：工具需要返回图片、文件或结构化多段内容时使用。ToolsNode 会优先使用增强型接口。
*/
func ImageSearchTool() {
	ctx := context.Background()
	imageTool, err := utils.InferEnhancedTool(
		"search_images",
		"根据关键词搜索图片，返回图片链接和描述",
		searchImages,
	)
	if err != nil {
		log.Fatal(err)
	}
	// 直接调用验证

	result, err := imageTool.InvokableRun(ctx, &schema.ToolArgument{
		Text: `{"query":"日落海滩"}`,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, part := range result.Parts {
		if part.Text != "" {
			fmt.Printf("文本: %s\n", part.Text)
		}
		if part.Image != nil && part.Image.URL != nil {
			fmt.Printf("图片: %s\n", *part.Image.URL)
		}
	}
}
