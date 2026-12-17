package figma

import (
	"context"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_mark3labs/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Mark3labs()

const (
	version = "0.1.0"
)

// BuildFigmaServer はFigma MCPサーバーを構築します
func BuildFigmaServer() {
	s := createFigmaServer()

	// サーバーを起動
	if err := mcpInfra.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}

func addPromptIntoServer(s *mcpInfraUsecases.MCPServer) *mcpInfraUsecases.MCPServer {
	prompt := mcpInfra.NewPrompt("system_prompt_01",
		mcpInfra.WithPromptDescription("This is a prompt for the Figma client."),
	)
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the Figma client.",
			Messages: []mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: mcpInfra.NewTextContent("You use this great client for Figma well"),
				},
			},
		}, nil
	})
	return s
}

// createFigmaServer はFigma MCPサーバーを作成します
func createFigmaServer() *mcpInfraUsecases.MCPServer {
	// 環境変数からFigma APIキーを取得
	apiKey := os.Getenv("FIGMA_API_KEY")
	if apiKey == "" {
		fmt.Println("Warning: FIGMA_API_KEY environment variable not set. API access will be restricted.")
	}

	// MCPサーバーを作成
	s := mcpInfra.NewMCPServer(
		"Figma API Server",
		version,
		mcpInfra.WithResourceCapabilities(false, false),
		mcpInfra.WithPromptCapabilities(true),
		mcpInfra.WithLogging(),
	)

	// Figmaクライアントを初期化
	client := NewFigmaClient(apiKey)

	// ツール1: Figmaデータの取得
	getFigmaDataTool := mcpInfra.NewTool("get_figma_data",
		mcpInfra.WithDescription("When the nodeId cannot be obtained, obtain the layout information about the entire Figma file"),
		mcpInfra.WithString("fileKey",
			mcpInfra.Required(),
			mcpInfra.Description("The key of the Figma file to fetch, often found in a provided URL like figma.com/(file|design)/<fileKey>/..."),
		),
		mcpInfra.WithString("nodeId",
			mcpInfra.Description("The ID of the node to fetch, often found as URL parameter node-id=<nodeId>, always use if provided"),
		),
		mcpInfra.WithNumber("depth",
			mcpInfra.Description("How many levels deep to traverse the node tree, only use if explicitly requested by the user"),
		),
	)
	mcpInfra.AddTool(s, getFigmaDataTool, handleGetFigmaData(client))

	// ツール2: Figma画像のダウンロード
	downloadFigmaImagesTool := mcpInfra.NewTool("download_figma_images",
		mcpInfra.WithDescription("Download SVG and PNG images used in a Figma file based on the IDs of image or icon nodes"),
		mcpInfra.WithString("fileKey",
			mcpInfra.Required(),
			mcpInfra.Description("The key of the Figma file containing the node"),
		),
		mcpInfra.WithArray("nodes",
			mcpInfra.Required(),
			mcpInfra.Description("The nodes to fetch as images"),
		),
		mcpInfra.WithString("localPath",
			mcpInfra.Required(),
			mcpInfra.Description("The absolute path to the directory where images are stored in the project. If the directory does not exist, it will be created. The format of this path should respect the directory format of the operating system you are running on. Don't use any special character escaping in the path name either."),
		),
	)
	mcpInfra.AddTool(s, downloadFigmaImagesTool, handleDownloadFigmaImages(client))

	// プロンプト
	s = addPromptIntoServer(s)

	return s
}

// handleGetFigmaData はFigmaデータ取得ハンドラーを返します
func handleGetFigmaData(client *FigmaClient) func(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	return func(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
		// パラメータの取得
		fileKey, err := request.RequireString("fileKey")
		if err != nil {
			return nil, err
		}

		nodeID := request.GetString("nodeId", "")
		depth := request.GetInt("depth", 0)

		// ログ出力
		var depthStr, nodeStr string
		if depth > 0 {
			depthStr = fmt.Sprintf("%d layers deep", depth)
		} else {
			depthStr = "all layers"
		}

		if nodeID != "" {
			nodeStr = fmt.Sprintf("node %s", nodeID)
		} else {
			nodeStr = "full file"
		}

		fmt.Fprintf(os.Stderr, "Fetching %s of %s from file %s\n", depthStr, nodeStr, fileKey)

		var design SimplifiedDesign

		// ノードIDが指定されている場合はノードを取得、そうでない場合はファイル全体を取得
		if nodeID != "" {
			design, err = client.GetNode(fileKey, nodeID, depth)
		} else {
			design, err = client.GetFile(fileKey, depth)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "Error fetching file %s: %v\n", fileKey, err)
			return mcpInfra.NewToolResultText(fmt.Sprintf("Error fetching file: %v", err)), nil
		}

		fmt.Fprintf(os.Stderr, "Successfully fetched file: %s\n", design.Name)

		// 結果をYAML形式に変換
		result := map[string]interface{}{
			"metadata": map[string]interface{}{
				"name":         design.Name,
				"lastModified": design.LastModified,
				"thumbnailUrl": design.ThumbnailURL,
			},
			"nodes":      design.Nodes,
			"globalVars": design.GlobalVars,
		}

		fmt.Fprintf(os.Stderr, "Generating YAML result from file\n")
		yamlResult, err := yaml.Marshal(result)
		if err != nil {
			return nil, err
		}

		fmt.Fprintf(os.Stderr, "Sending result to client\n")
		return mcpInfra.NewToolResultText(string(yamlResult)), nil
	}
}

// handleDownloadFigmaImages はFigma画像ダウンロードハンドラーを返します
func handleDownloadFigmaImages(client *FigmaClient) func(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	return func(ctx context.Context, request mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
		// パラメータの取得
		fileKey, err := request.RequireString("fileKey")
		if err != nil {
			return nil, err
		}

		localPath, err := request.RequireString("localPath")
		if err != nil {
			return nil, err
		}

		// ノードの解析 - GetRawArguments()を使用してanyから配列を取得
		args := request.GetArguments()
		nodesInterface, ok := args["nodes"]
		if !ok {
			return nil, fmt.Errorf("nodes parameter is required")
		}

		nodesArray, ok := nodesInterface.([]interface{})
		if !ok {
			return nil, fmt.Errorf("nodes parameter must be an array")
		}
		renderRequests := make([]FetchImageParams, 0)
		imageFills := make([]FetchImageFillParams, 0)

		for _, nodeObj := range nodesArray {
			var nodeID string

			// ノードが文字列の場合（単純なノードID）
			if nodeStr, ok := nodeObj.(string); ok {
				nodeID = nodeStr
				// ファイル名をノードIDから生成
				fileName := fmt.Sprintf("node_%s.png", nodeID)

				renderRequests = append(renderRequests, FetchImageParams{
					NodeID:   nodeID,
					FileName: fileName,
					FileType: "png",
				})
			} else if nodeMap, ok := nodeObj.(map[string]interface{}); ok {
				// ノードがオブジェクトの場合（詳細情報付き）
				nodeID = nodeMap["nodeId"].(string)
				fileName := nodeMap["fileName"].(string)

				// imageRefがある場合は画像フィル、ない場合はレンダリング
				if imageRef, ok := nodeMap["imageRef"]; ok && imageRef != nil && imageRef.(string) != "" {
					imageFills = append(imageFills, FetchImageFillParams{
						NodeID:   nodeID,
						ImageRef: imageRef.(string),
						FileName: fileName,
					})
				} else {
					fileType := "png"
					if len(fileName) > 4 && fileName[len(fileName)-4:] == ".svg" {
						fileType = "svg"
					}
					renderRequests = append(renderRequests, FetchImageParams{
						NodeID:   nodeID,
						FileName: fileName,
						FileType: fileType,
					})
				}
			} else {
				return mcpInfra.NewToolResultText("[Error] Invalid node format in request"), nil
			}
		}

		// 画像フィルのダウンロード
		var fillDownloads []string
		if len(imageFills) > 0 {
			var err error
			fillDownloads, err = client.GetImageFills(fileKey, imageFills, localPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error downloading image fills: %v\n", err)
				return mcpInfra.NewToolResultText(fmt.Sprintf("Error downloading image fills: %v", err)), nil
			}
		}

		// レンダリング画像のダウンロード
		var renderDownloads []string
		if len(renderRequests) > 0 {
			var err error
			renderDownloads, err = client.GetImages(fileKey, renderRequests, localPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error downloading rendered images: %v\n", err)
				return mcpInfra.NewToolResultText(fmt.Sprintf("Error downloading rendered images: %v", err)), nil
			}
		}

		// 結果の結合
		downloads := append(fillDownloads, renderDownloads...)
		if len(downloads) == 0 {
			return mcpInfra.NewToolResultText("No images were downloaded"), nil
		}

		return mcpInfra.NewToolResultText(fmt.Sprintf("Success, %d images downloaded: %s", len(downloads), downloads)), nil
	}
}
