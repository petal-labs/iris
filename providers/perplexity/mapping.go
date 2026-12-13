package perplexity

import (
	"bytes"
	"encoding/json"

	"github.com/petal-labs/iris/v2/core"
)

// minMaxTokens is the smallest max_tokens value the Perplexity chat
// completions API accepts. Smaller values are rejected with HTTP 400.
const minMaxTokens = 16

// emptyToolParameters is the JSON Schema sent for a tool with no arguments.
// The chat completions schema requires parameters.type and parameters.properties.
var emptyToolParameters = json.RawMessage(`{"type":"object","properties":{}}`)

// mapMessages converts Iris messages to Perplexity message format.
func mapMessages(msgs []core.Message) []perplexityMessage {
	result := make([]perplexityMessage, len(msgs))
	for i, msg := range msgs {
		result[i] = perplexityMessage{
			Role:    string(msg.Role),
			Content: msg.Content,
		}
	}
	return result
}

// mapTools converts Iris tools to Perplexity tool format.
// A tool with an empty schema (no parameters) is transmitted with an object
// schema so name, description, and parameters are all present on function.
func mapTools(irisTools []core.Tool) []perplexityTool {
	if len(irisTools) == 0 {
		return nil
	}

	result := make([]perplexityTool, len(irisTools))
	for i, t := range irisTools {
		result[i] = perplexityTool{
			Type: "function",
			Function: perplexityFunction{
				Name:        t.Name(),
				Description: t.Description(),
				Parameters:  toolParameters(t.Schema().JSONSchema),
			},
		}
	}
	return result
}

// toolParameters returns a parameters object the chat completions schema accepts.
// Missing, null, and empty-object schemas become {"type":"object","properties":{}}.
func toolParameters(schema json.RawMessage) json.RawMessage {
	trimmed := bytes.TrimSpace(schema)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("{}")) || bytes.Equal(trimmed, []byte("null")) {
		return emptyToolParameters
	}
	return schema
}

// clampMaxTokens returns the max_tokens value to send. Values below the
// Perplexity minimum are raised to that minimum. The caller's pointer is not
// modified. A nil input stays nil so the field is omitted.
func clampMaxTokens(n *int) *int {
	if n == nil {
		return nil
	}
	v := *n
	if v < minMaxTokens {
		v = minMaxTokens
	}
	return &v
}

// mapReasoningEffort converts Iris ReasoningEffort to Perplexity's reasoning_effort string.
// Perplexity supports: minimal, low, medium, high
func mapReasoningEffort(effort core.ReasoningEffort) string {
	switch effort {
	case core.ReasoningEffortLow:
		return "low"
	case core.ReasoningEffortMedium:
		return "medium"
	case core.ReasoningEffortHigh, core.ReasoningEffortXHigh:
		return "high"
	default:
		return ""
	}
}

// buildRequest creates a Perplexity API request from an Iris ChatRequest.
func buildRequest(req *core.ChatRequest, stream bool) *perplexityRequest {
	pReq := &perplexityRequest{
		Model:    string(req.Model),
		Messages: mapMessages(req.Messages),
		Stream:   stream,
	}

	// Only set optional fields if provided
	if req.Temperature != nil {
		pReq.Temperature = req.Temperature
	}

	pReq.MaxTokens = clampMaxTokens(req.MaxTokens)

	// Map tools if present
	if len(req.Tools) > 0 {
		pReq.Tools = mapTools(req.Tools)
		pReq.ToolChoice = "auto"
	}

	// Map reasoning effort if set
	if req.ReasoningEffort != "" && req.ReasoningEffort != core.ReasoningEffortNone {
		pReq.ReasoningEffort = mapReasoningEffort(req.ReasoningEffort)
	}

	// Map web-search grounding options if set
	if req.SearchOptions != nil {
		pReq.SearchDomainFilter = req.SearchOptions.SearchDomainFilter
		pReq.SearchRecencyFilter = string(req.SearchOptions.Recency)
		pReq.SearchMode = string(req.SearchOptions.Mode)
	}

	return pReq
}

// mapResponse converts a Perplexity response to an Iris ChatResponse.
func mapResponse(resp *perplexityResponse) (*core.ChatResponse, error) {
	result := &core.ChatResponse{
		ID:        resp.ID,
		Model:     core.ModelID(resp.Model),
		Citations: resp.Citations,
	}

	// Map usage if present
	if resp.Usage != nil {
		result.Usage = core.TokenUsage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		}
	}

	// Extract content from first choice
	if len(resp.Choices) > 0 {
		choice := resp.Choices[0]
		if choice.Message != nil {
			result.Output = choice.Message.Content

			// Map tool calls if present
			if len(choice.Message.ToolCalls) > 0 {
				toolCalls, err := mapToolCalls(choice.Message.ToolCalls)
				if err != nil {
					return nil, err
				}
				result.ToolCalls = toolCalls
			}
		}
	}

	return result, nil
}

// mapToolCalls converts Perplexity tool calls to Iris ToolCalls.
func mapToolCalls(calls []perplexityToolCall) ([]core.ToolCall, error) {
	result := make([]core.ToolCall, len(calls))

	for i, call := range calls {
		// Validate that arguments is valid JSON
		if !json.Valid([]byte(call.Function.Arguments)) {
			return nil, ErrToolArgsInvalidJSON
		}

		result[i] = core.ToolCall{
			ID:        call.ID,
			Name:      call.Function.Name,
			Arguments: json.RawMessage(call.Function.Arguments),
		}
	}

	return result, nil
}
