package sequentialthinking

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	mcpInfraUsecases "github.com/landmaster135/devbox/internal/mcp_infra_official/usecases"
	usecases "github.com/landmaster135/devbox/internal/sequential_thinking/usecases"
)

var mcpInfra = mcpInfraUsecases.NewService(nil).Official()

func handleSequentialThinking(ctx context.Context, request *mcpInfraUsecases.CallToolRequest) (*mcpInfraUsecases.CallToolResult, error) {
	var args map[string]any
	if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
		return nil, err
	}
	result, err := usecases.NewSequentialThinkingService().HandleSequentialThinking(args)
	if err != nil {
		return nil, fmt.Errorf("シーケンシャルシンキング処理に失敗しました: %w", err)
	}
	return &mcpInfraUsecases.CallToolResult{Content: []mcpInfraUsecases.Content{&mcpInfraUsecases.TextContent{Text: result}}}, nil
}
func addPromptIntoServer(s *mcpInfraUsecases.Server) *mcpInfraUsecases.Server {
	mcpInfra.AddPrompt(s, &mcpInfraUsecases.Prompt{
		Name:        "system_prompt_01",
		Description: "This is a prompt for the sequential thinking.",
	}, func(context.Context, *mcpInfraUsecases.GetPromptRequest) (*mcpInfraUsecases.GetPromptResult, error) {
		return &mcpInfraUsecases.GetPromptResult{
			Description: "System prompt for the sequential thinking.",
			Messages: []*mcpInfraUsecases.PromptMessage{
				{
					Role:    mcpInfraUsecases.RoleAssistant,
					Content: &mcpInfraUsecases.TextContent{Text: "You use this great sequential thinking well."},
				},
			},
		}, nil
	})
	return s
}
func createSequentialThinkingServer() (*mcpInfraUsecases.Server, error) {
	s := mcpInfra.NewServer("Sequential Thinking Server", "0.2.0")
	min := float64(1)
	tool := mcpInfra.NewTool(
		"sequentialthinking",
		`A detailed tool for dynamic and reflective problem-solving through thoughts.
This tool helps analyze problems through a flexible thinking process that can adapt and evolve.
Each thought can build on, question, or revise previous insights as understanding deepens.

When to use this tool:
- Breaking down complex problems into steps
- Planning and design with room for revision
- Analysis that might need course correction
- Problems where the full scope might not be clear initially
- Problems that require a multi-step solution
- Tasks that need to maintain context over multiple steps
- Situations where irrelevant information needs to be filtered out

Key features:
- You can adjust total_thoughts up or down as you progress
- You can question or revise previous thoughts
- You can add more thoughts even after reaching what seemed like the end
- You can express uncertainty and explore alternative approaches
- Not every thought needs to build linearly - you can branch or backtrack
- Generates a solution hypothesis
- Verifies the hypothesis based on the Chain of Thought steps
- Repeats the process until satisfied
- Provides a correct answer

Parameters explained:
- thought: Your current thinking step, which can include:
* Regular analytical steps
* Revisions of previous thoughts
* Questions about previous decisions
* Realizations about needing more analysis
* Changes in approach
* Hypothesis generation
* Hypothesis verification
- next_thought_needed: True if you need more thinking, even if at what seemed like the end
- thought_number: Current number in sequence (can go beyond initial total if needed)
- total_thoughts: Current estimate of thoughts needed (can be adjusted up/down)
- is_revision: A boolean indicating if this thought revises previous thinking
- revises_thought: If is_revision is true, which thought number is being reconsidered
- branch_from_thought: If branching, which thought number is the branching point
- branch_id: Identifier for the current branch (if any)
- needs_more_thoughts: If reaching end but realizing more thoughts needed

You should:
1. Start with an initial estimate of needed thoughts, but be ready to adjust
2. Feel free to question or revise previous thoughts
3. Don't hesitate to add more thoughts if needed, even at the "end"
4. Express uncertainty when present
5. Mark thoughts that revise previous thinking or branch into new paths
6. Ignore information that is irrelevant to the current step
7. Generate a solution hypothesis when appropriate
8. Verify the hypothesis based on the Chain of Thought steps
9. Repeat the process until satisfied with the solution
10. Provide a single, ideally correct answer as the final output
11. Only set next_thought_needed to false when truly done and a satisfactory answer is reached`,
		mcpInfraUsecases.Property{
			Name:        "thought",
			Type:        "string",
			Required:    true,
			Description: "Your current thinking step",
		},
		mcpInfraUsecases.Property{
			Name:        "nextThoughtNeeded",
			Type:        "boolean",
			Required:    true,
			Description: "Whether another thought step is needed",
		},
		mcpInfraUsecases.Property{
			Name:        "thoughtNumber",
			Type:        "number",
			Required:    true,
			Minimum:     &min,
			Description: "Current thought number",
		},
		mcpInfraUsecases.Property{
			Name:        "totalThoughts",
			Type:        "number",
			Required:    true,
			Minimum:     &min,
			Description: "Estimated total thoughts needed",
		},
		mcpInfraUsecases.Property{
			Name:        "isRevision",
			Type:        "boolean",
			Description: "Whether this revises previous thinking",
		},
		mcpInfraUsecases.Property{
			Name:        "revisesThought",
			Type:        "number",
			Minimum:     &min,
			Description: "Which thought is being reconsidered",
		},
		mcpInfraUsecases.Property{
			Name:        "branchFromThought",
			Type:        "number",
			Minimum:     &min,
			Description: "Branching point thought number",
		},
		mcpInfraUsecases.Property{
			Name:        "branchId",
			Type:        "string",
			Description: "Branch identifier",
		},
		mcpInfraUsecases.Property{
			Name:        "needsMoreThoughts",
			Type:        "boolean",
			Description: "If more thoughts are needed",
		},
	)
	if err := mcpInfra.AddTool(s, tool, handleSequentialThinking); err != nil {
		return nil, err
	}
	return addPromptIntoServer(s), nil
}
func BuildSequentialThinkingServer() {
	s, err := createSequentialThinkingServer()
	if err == nil {
		err = mcpInfra.Run(context.Background(), s)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
