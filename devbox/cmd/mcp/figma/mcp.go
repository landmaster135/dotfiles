package figma

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

const (
	version = "0.1.0"
)

// BuildFigmaServer はFigma MCPサーバーを構築します
func BuildFigmaServer() {
	s, err := createFigmaServer()

	// サーバーを起動
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

func addPromptIntoServer(s *mcpInfraUsecases.Server) *mcpInfraUsecases.Server {
	prompt := &mcpInfraUsecases.Prompt{
		Name:        "system_prompt_01",
		Description: "This is a prompt for the Figma client.",
	}
	mcpInfra.AddPrompt(s, prompt, func(ctx context.Context, request *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the Figma client.",
			Messages: []*mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: &mcpInfraUsecases.TextContent{Text: "You use this great client for Figma well"},
				},
			},
		}, nil
	})
	return s
}

// createFigmaServer はFigma MCPサーバーを作成します
func createFigmaServer() (*mcpInfraUsecases.Server, error) {
	// 環境変数からFigma APIキーを取得
	apiKey := os.Getenv("FIGMA_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Warning: FIGMA_API_KEY environment variable not set. API access will be restricted.")
	}

	// MCPサーバーを作成
	s := mcpInfra.NewServer("Figma API Server", version)

	// Figmaクライアントを初期化
	client := NewFigmaClient(apiKey)

	// ツール1: Figmaデータの取得
	getFigmaDataTool := mcpInfra.NewTool(
		"get_figma_data",
		"When the nodeId cannot be obtained, obtain the layout information about the entire Figma file",
		mcpInfraUsecases.Property{
			Name:        "fileKey",
			Type:        "string",
			Required:    true,
			Description: "The key of the Figma file to fetch, often found in a provided URL like figma.com/(file|design)/<fileKey>/...",
		},
		mcpInfraUsecases.Property{
			Name:        "nodeId",
			Type:        "string",
			Description: "The ID of the node to fetch, often found as URL parameter node-id=<nodeId>, always use if provided",
		},
		mcpInfraUsecases.Property{
			Name:        "depth",
			Type:        "integer",
			Description: "How many levels deep to traverse the node tree, only use if explicitly requested by the user",
		},
	)
	if err := mcpInfra.AddTool(s, getFigmaDataTool, handleGetFigmaData(client)); err != nil {
		return nil, err
	}

	// ツール2: Figma画像のダウンロード
	downloadFigmaImagesTool := mcpInfra.NewTool(
		"download_figma_images",
		"Download SVG and PNG images used in a Figma file based on the IDs of image or icon nodes",
		mcpInfraUsecases.Property{
			Name:        "fileKey",
			Type:        "string",
			Required:    true,
			Description: "The key of the Figma file containing the node",
		},
		mcpInfraUsecases.Property{
			Name:        "nodes",
			Type:        "array",
			Required:    true,
			Description: "The nodes to fetch as images",
		},
		mcpInfraUsecases.Property{
			Name:        "localPath",
			Type:        "string",
			Required:    true,
			Description: "The absolute path to the directory where images are stored in the project.",
		},
	)
	if err := mcpInfra.AddTool(s, downloadFigmaImagesTool, handleDownloadFigmaImages(client)); err != nil {
		return nil, err
	}

	// プロンプト
	s = addPromptIntoServer(s)

	return s, nil
}

// handleGetFigmaData はFigmaデータ取得ハンドラーを返します
func handleGetFigmaData(client *FigmaClient) mcpInfraUsecases.ToolHandler {
	return func(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
		// パラメータの取得
		var args struct {
			FileKey string `json:"fileKey"`
			NodeID  string `json:"nodeId"`
			Depth   int    `json:"depth"`
		}
		if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
			return nil, err
		}
		fileKey, nodeID, depth := args.FileKey, args.NodeID, args.Depth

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
		var err error

		// ノードIDが指定されている場合はノードを取得、そうでない場合はファイル全体を取得
		if nodeID != "" {
			design, err = client.GetNode(fileKey, nodeID, depth)
		} else {
			design, err = client.GetFile(fileKey, depth)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "Error fetching file %s: %v\n", fileKey, err)
			return nil, fmt.Errorf("error fetching file: %w", err)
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
		return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: string(yamlResult)}}}, nil
	}
}

// handleDownloadFigmaImages はFigma画像ダウンロードハンドラーを返します
func handleDownloadFigmaImages(client *FigmaClient) mcpInfraUsecases.ToolHandler {
	return func(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
		// パラメータの取得
		var args struct {
			FileKey   string `json:"fileKey"`
			LocalPath string `json:"localPath"`
			Nodes     []any  `json:"nodes"`
		}
		if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
			return nil, err
		}
		fileKey, localPath, nodesArray := args.FileKey, args.LocalPath, args.Nodes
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
				var ok bool
				nodeID, ok = nodeMap["nodeId"].(string)
				if !ok {
					return nil, fmt.Errorf("nodeId must be a string")
				}
				fileName, ok := nodeMap["fileName"].(string)
				if !ok {
					return nil, fmt.Errorf("fileName must be a string")
				}

				// imageRefがある場合は画像フィル、ない場合はレンダリング
				if imageRef, ok := nodeMap["imageRef"].(string); ok && imageRef != "" {
					imageFills = append(imageFills, FetchImageFillParams{
						NodeID:   nodeID,
						ImageRef: imageRef,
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
				return nil, fmt.Errorf("invalid node format in request")
			}
		}

		// 画像フィルのダウンロード
		var fillDownloads []string
		if len(imageFills) > 0 {
			var err error
			fillDownloads, err = client.GetImageFills(fileKey, imageFills, localPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error downloading image fills: %v\n", err)
				return nil, fmt.Errorf("error downloading image fills: %w", err)
			}
		}

		// レンダリング画像のダウンロード
		var renderDownloads []string
		if len(renderRequests) > 0 {
			var err error
			renderDownloads, err = client.GetImages(fileKey, renderRequests, localPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error downloading rendered images: %v\n", err)
				return nil, fmt.Errorf("error downloading rendered images: %w", err)
			}
		}

		// 結果の結合
		downloads := append(fillDownloads, renderDownloads...)
		if len(downloads) == 0 {
			return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: "No images were downloaded"}}}, nil
		}

		return &mcpInfraUsecases.CallToolResult{
			Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: fmt.Sprintf("Success, %d images downloaded: %s", len(downloads), downloads)}},
		}, nil
	}
}
