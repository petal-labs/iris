package perplexity

import (
	"encoding/json"
	"testing"

	"github.com/petal-labs/iris/v2/core"
)

func TestMapMessages(t *testing.T) {
	msgs := []core.Message{
		{Role: core.RoleSystem, Content: "You are a helpful assistant."},
		{Role: core.RoleUser, Content: "Hello"},
		{Role: core.RoleAssistant, Content: "Hi there!"},
	}

	result := mapMessages(msgs)

	if len(result) != 3 {
		t.Fatalf("mapMessages() returned %d messages, want 3", len(result))
	}

	tests := []struct {
		index   int
		role    string
		content string
	}{
		{0, "system", "You are a helpful assistant."},
		{1, "user", "Hello"},
		{2, "assistant", "Hi there!"},
	}

	for _, tt := range tests {
		if result[tt.index].Role != tt.role {
			t.Errorf("result[%d].Role = %q, want %q", tt.index, result[tt.index].Role, tt.role)
		}
		if result[tt.index].Content != tt.content {
			t.Errorf("result[%d].Content = %q, want %q", tt.index, result[tt.index].Content, tt.content)
		}
	}
}

func TestMapTools(t *testing.T) {
	t.Run("empty tools", func(t *testing.T) {
		result := mapTools(nil)
		if result != nil {
			t.Errorf("mapTools(nil) = %v, want nil", result)
		}

		result = mapTools([]core.Tool{})
		if result != nil {
			t.Errorf("mapTools([]) = %v, want nil", result)
		}
	})

	t.Run("with tools", func(t *testing.T) {
		tools := []core.Tool{
			&mockTool{name: "get_weather", description: "Get weather for a city"},
			&mockTool{name: "search", description: "Search the web"},
		}

		result := mapTools(tools)

		if len(result) != 2 {
			t.Fatalf("mapTools() returned %d tools, want 2", len(result))
		}

		if result[0].Type != "function" {
			t.Errorf("result[0].Type = %q, want %q", result[0].Type, "function")
		}
		if result[0].Function.Name != "get_weather" {
			t.Errorf("result[0].Function.Name = %q, want %q", result[0].Function.Name, "get_weather")
		}
		if result[0].Function.Description != "Get weather for a city" {
			t.Errorf("result[0].Function.Description = %q, want %q", result[0].Function.Description, "Get weather for a city")
		}

		if result[1].Function.Name != "search" {
			t.Errorf("result[1].Function.Name = %q, want %q", result[1].Function.Name, "search")
		}
	})
}

func TestMapReasoningEffort(t *testing.T) {
	tests := []struct {
		effort core.ReasoningEffort
		want   string
	}{
		{core.ReasoningEffortNone, ""},
		{core.ReasoningEffortLow, "low"},
		{core.ReasoningEffortMedium, "medium"},
		{core.ReasoningEffortHigh, "high"},
		{core.ReasoningEffortXHigh, "high"}, // maps to high
		{core.ReasoningEffort("unknown"), ""},
	}

	for _, tt := range tests {
		t.Run(string(tt.effort), func(t *testing.T) {
			got := mapReasoningEffort(tt.effort)
			if got != tt.want {
				t.Errorf("mapReasoningEffort(%q) = %q, want %q", tt.effort, got, tt.want)
			}
		})
	}
}

func TestBuildRequest(t *testing.T) {
	t.Run("basic request", func(t *testing.T) {
		req := &core.ChatRequest{
			Model: "sonar",
			Messages: []core.Message{
				{Role: core.RoleUser, Content: "Hello"},
			},
		}

		result := buildRequest(req, false)

		if result.Model != "sonar" {
			t.Errorf("Model = %q, want %q", result.Model, "sonar")
		}
		if result.Stream {
			t.Error("Stream should be false")
		}
		if len(result.Messages) != 1 {
			t.Fatalf("Messages count = %d, want 1", len(result.Messages))
		}
	})

	t.Run("with stream", func(t *testing.T) {
		req := &core.ChatRequest{
			Model:    "sonar",
			Messages: []core.Message{{Role: core.RoleUser, Content: "Hello"}},
		}

		result := buildRequest(req, true)

		if !result.Stream {
			t.Error("Stream should be true")
		}
	})

	t.Run("with temperature and max tokens", func(t *testing.T) {
		temp := float32(0.7)
		maxTokens := 100

		req := &core.ChatRequest{
			Model:       "sonar",
			Messages:    []core.Message{{Role: core.RoleUser, Content: "Hello"}},
			Temperature: &temp,
			MaxTokens:   &maxTokens,
		}

		result := buildRequest(req, false)

		if result.Temperature == nil || *result.Temperature != 0.7 {
			t.Errorf("Temperature = %v, want 0.7", result.Temperature)
		}
		if result.MaxTokens == nil || *result.MaxTokens != 100 {
			t.Errorf("MaxTokens = %v, want 100", result.MaxTokens)
		}
	})

	t.Run("with tools", func(t *testing.T) {
		req := &core.ChatRequest{
			Model:    "sonar",
			Messages: []core.Message{{Role: core.RoleUser, Content: "Hello"}},
			Tools: []core.Tool{
				&mockTool{name: "test_tool", description: "A test tool"},
			},
		}

		result := buildRequest(req, false)

		if len(result.Tools) != 1 {
			t.Fatalf("Tools count = %d, want 1", len(result.Tools))
		}
		if result.ToolChoice != "auto" {
			t.Errorf("ToolChoice = %q, want %q", result.ToolChoice, "auto")
		}
	})

	t.Run("with reasoning effort", func(t *testing.T) {
		req := &core.ChatRequest{
			Model:           "sonar-reasoning-pro",
			Messages:        []core.Message{{Role: core.RoleUser, Content: "Hello"}},
			ReasoningEffort: core.ReasoningEffortHigh,
		}

		result := buildRequest(req, false)

		if result.ReasoningEffort != "high" {
			t.Errorf("ReasoningEffort = %q, want %q", result.ReasoningEffort, "high")
		}
	})

	t.Run("reasoning effort none is omitted", func(t *testing.T) {
		req := &core.ChatRequest{
			Model:           "sonar",
			Messages:        []core.Message{{Role: core.RoleUser, Content: "Hello"}},
			ReasoningEffort: core.ReasoningEffortNone,
		}

		result := buildRequest(req, false)

		if result.ReasoningEffort != "" {
			t.Errorf("ReasoningEffort should be empty for None, got %q", result.ReasoningEffort)
		}
	})
}

func TestMapResponse(t *testing.T) {
	t.Run("basic response", func(t *testing.T) {
		resp := &perplexityResponse{
			ID:    "resp-123",
			Model: "sonar",
			Choices: []perplexityChoice{
				{
					Index: 0,
					Message: &perplexityRespMsg{
						Role:    "assistant",
						Content: "Hello! How can I help you?",
					},
					FinishReason: "stop",
				},
			},
			Usage: &perplexityUsage{
				PromptTokens:     10,
				CompletionTokens: 20,
				TotalTokens:      30,
			},
		}

		result, err := mapResponse(resp)
		if err != nil {
			t.Fatalf("mapResponse() error = %v", err)
		}

		if result.ID != "resp-123" {
			t.Errorf("ID = %q, want %q", result.ID, "resp-123")
		}
		if result.Model != "sonar" {
			t.Errorf("Model = %q, want %q", result.Model, "sonar")
		}
		if result.Output != "Hello! How can I help you?" {
			t.Errorf("Output = %q, want %q", result.Output, "Hello! How can I help you?")
		}
		if result.Usage.PromptTokens != 10 {
			t.Errorf("PromptTokens = %d, want 10", result.Usage.PromptTokens)
		}
		if result.Usage.CompletionTokens != 20 {
			t.Errorf("CompletionTokens = %d, want 20", result.Usage.CompletionTokens)
		}
		if result.Usage.TotalTokens != 30 {
			t.Errorf("TotalTokens = %d, want 30", result.Usage.TotalTokens)
		}
	})

	t.Run("with tool calls", func(t *testing.T) {
		resp := &perplexityResponse{
			ID:    "resp-456",
			Model: "sonar",
			Choices: []perplexityChoice{
				{
					Index: 0,
					Message: &perplexityRespMsg{
						Role:    "assistant",
						Content: "",
						ToolCalls: []perplexityToolCall{
							{
								ID:   "call_1",
								Type: "function",
								Function: perplexityFunctionCall{
									Name:      "get_weather",
									Arguments: `{"city": "Tokyo"}`,
								},
							},
						},
					},
					FinishReason: "tool_calls",
				},
			},
		}

		result, err := mapResponse(resp)
		if err != nil {
			t.Fatalf("mapResponse() error = %v", err)
		}

		if len(result.ToolCalls) != 1 {
			t.Fatalf("ToolCalls count = %d, want 1", len(result.ToolCalls))
		}
		if result.ToolCalls[0].ID != "call_1" {
			t.Errorf("ToolCall.ID = %q, want %q", result.ToolCalls[0].ID, "call_1")
		}
		if result.ToolCalls[0].Name != "get_weather" {
			t.Errorf("ToolCall.Name = %q, want %q", result.ToolCalls[0].Name, "get_weather")
		}
	})

	t.Run("empty choices", func(t *testing.T) {
		resp := &perplexityResponse{
			ID:      "resp-789",
			Model:   "sonar",
			Choices: []perplexityChoice{},
		}

		result, err := mapResponse(resp)
		if err != nil {
			t.Fatalf("mapResponse() error = %v", err)
		}

		if result.Output != "" {
			t.Errorf("Output should be empty, got %q", result.Output)
		}
	})

	t.Run("no usage", func(t *testing.T) {
		resp := &perplexityResponse{
			ID:    "resp-abc",
			Model: "sonar",
			Choices: []perplexityChoice{
				{Message: &perplexityRespMsg{Content: "Hi"}},
			},
			Usage: nil,
		}

		result, err := mapResponse(resp)
		if err != nil {
			t.Fatalf("mapResponse() error = %v", err)
		}

		if result.Usage.TotalTokens != 0 {
			t.Errorf("Usage should be zero, got %+v", result.Usage)
		}
	})
}

func TestMapToolCalls(t *testing.T) {
	t.Run("valid tool calls", func(t *testing.T) {
		calls := []perplexityToolCall{
			{
				ID:   "call_1",
				Type: "function",
				Function: perplexityFunctionCall{
					Name:      "get_weather",
					Arguments: `{"city": "NYC"}`,
				},
			},
			{
				ID:   "call_2",
				Type: "function",
				Function: perplexityFunctionCall{
					Name:      "search",
					Arguments: `{"query": "news"}`,
				},
			},
		}

		result, err := mapToolCalls(calls)
		if err != nil {
			t.Fatalf("mapToolCalls() error = %v", err)
		}

		if len(result) != 2 {
			t.Fatalf("Result length = %d, want 2", len(result))
		}

		if result[0].ID != "call_1" {
			t.Errorf("result[0].ID = %q, want %q", result[0].ID, "call_1")
		}
		if result[0].Name != "get_weather" {
			t.Errorf("result[0].Name = %q, want %q", result[0].Name, "get_weather")
		}

		// Verify arguments are valid JSON
		var args map[string]string
		if err := json.Unmarshal(result[0].Arguments, &args); err != nil {
			t.Errorf("Failed to unmarshal arguments: %v", err)
		}
		if args["city"] != "NYC" {
			t.Errorf("args[city] = %q, want %q", args["city"], "NYC")
		}
	})

	t.Run("invalid JSON arguments", func(t *testing.T) {
		calls := []perplexityToolCall{
			{
				ID:   "call_1",
				Type: "function",
				Function: perplexityFunctionCall{
					Name:      "test",
					Arguments: `{invalid json}`,
				},
			},
		}

		_, err := mapToolCalls(calls)
		if err == nil {
			t.Fatal("mapToolCalls() should return error for invalid JSON")
		}
		if err != ErrToolArgsInvalidJSON {
			t.Errorf("err = %v, want ErrToolArgsInvalidJSON", err)
		}
	})
}

// mockTool is a simple tool implementation for testing.
type mockTool struct {
	name        string
	description string
	schema      json.RawMessage
}

func TestMapToolsWireFormat(t *testing.T) {
	schema := json.RawMessage(`{"type":"object","properties":{"location":{"type":"string"}},"required":["location"]}`)
	tools := []core.Tool{
		&mockTool{
			name:        "get_weather",
			description: "Get the current weather in a given location",
			schema:      schema,
		},
	}

	body, err := json.Marshal(mapTools(tools))
	if err != nil {
		t.Fatalf("json.Marshal(mapTools()) error = %v", err)
	}

	var got []map[string]any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("json.Unmarshal(tools) error = %v\nbody: %s", err, body)
	}
	if len(got) != 1 {
		t.Fatalf("tools count = %d, want 1; body: %s", len(got), body)
	}
	if got[0]["type"] != "function" {
		t.Errorf("type = %v, want function", got[0]["type"])
	}
	// Perplexity chat completions validate the nested function object.
	// Top-level name/description/parameters are ignored and rejected as missing.
	fn, ok := got[0]["function"].(map[string]any)
	if !ok {
		t.Fatalf("function = %#v, want object; body: %s", got[0]["function"], body)
	}
	if fn["name"] != "get_weather" {
		t.Errorf("function.name = %v, want get_weather", fn["name"])
	}
	if fn["description"] != "Get the current weather in a given location" {
		t.Errorf("function.description = %v", fn["description"])
	}
	params, ok := fn["parameters"].(map[string]any)
	if !ok {
		t.Fatalf("function.parameters = %#v, want object; body: %s", fn["parameters"], body)
	}
	if params["type"] != "object" {
		t.Errorf("function.parameters.type = %v, want object", params["type"])
	}
	if _, ok := params["properties"].(map[string]any); !ok {
		t.Errorf("function.parameters.properties = %#v, want object", params["properties"])
	}
	if _, topName := got[0]["name"]; topName {
		t.Errorf("tool must not repeat name at the top level; body: %s", body)
	}
}

func TestMapToolsEmptySchemaStillSendsParameters(t *testing.T) {
	cases := []struct {
		name   string
		schema json.RawMessage
	}{
		{name: "nil schema", schema: nil},
		{name: "empty schema", schema: json.RawMessage(`{}`)},
		{name: "null schema", schema: json.RawMessage(`null`)},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			body, err := json.Marshal(mapTools([]core.Tool{
				&mockTool{name: "ping", description: "", schema: tt.schema},
			}))
			if err != nil {
				t.Fatalf("json.Marshal(mapTools()) error = %v", err)
			}

			var got []map[string]any
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatalf("json.Unmarshal(tools) error = %v\nbody: %s", err, body)
			}
			fn, ok := got[0]["function"].(map[string]any)
			if !ok {
				t.Fatalf("function = %#v, want object; body: %s", got[0]["function"], body)
			}
			if _, ok := fn["description"].(string); !ok {
				t.Errorf("function.description missing; body: %s", body)
			}
			if fn["name"] != "ping" {
				t.Errorf("function.name = %v, want ping", fn["name"])
			}
			params, ok := fn["parameters"].(map[string]any)
			if !ok {
				t.Fatalf("function.parameters = %#v, want object schema; body: %s", fn["parameters"], body)
			}
			if params["type"] != "object" {
				t.Errorf("function.parameters.type = %v, want object", params["type"])
			}
			props, ok := params["properties"].(map[string]any)
			if !ok {
				t.Fatalf("function.parameters.properties = %#v, want object", params["properties"])
			}
			if len(props) != 0 {
				t.Errorf("function.parameters.properties = %v, want empty object", props)
			}
		})
	}
}

func TestBuildRequestMaxTokensFloor(t *testing.T) {
	t.Run("below minimum is raised to 16", func(t *testing.T) {
		for _, n := range []int{-1, 0, 10, 15} {
			maxTokens := n
			req := &core.ChatRequest{
				Model:     "sonar",
				Messages:  []core.Message{{Role: core.RoleUser, Content: "Hello"}},
				MaxTokens: &maxTokens,
			}

			result := buildRequest(req, false)
			if result.MaxTokens == nil || *result.MaxTokens != 16 {
				t.Fatalf("MaxTokens(%d) = %v, want 16", n, result.MaxTokens)
			}
			if maxTokens != n {
				t.Fatalf("caller MaxTokens mutated from %d to %d", n, maxTokens)
			}
			if result.MaxTokens == &maxTokens {
				t.Fatal("clamped MaxTokens aliases the caller pointer")
			}
		}
	})

	t.Run("minimum and above are unchanged", func(t *testing.T) {
		for _, n := range []int{16, 100} {
			maxTokens := n
			req := &core.ChatRequest{
				Model:     "sonar",
				Messages:  []core.Message{{Role: core.RoleUser, Content: "Hello"}},
				MaxTokens: &maxTokens,
			}
			result := buildRequest(req, false)
			if result.MaxTokens == nil || *result.MaxTokens != n {
				t.Errorf("MaxTokens(%d) = %v, want %d", n, result.MaxTokens, n)
			}
		}
	})

	t.Run("unset stays omitted", func(t *testing.T) {
		req := &core.ChatRequest{
			Model:    "sonar",
			Messages: []core.Message{{Role: core.RoleUser, Content: "Hello"}},
		}
		result := buildRequest(req, false)
		if result.MaxTokens != nil {
			t.Errorf("MaxTokens = %v, want nil", result.MaxTokens)
		}
	})
}

func (t *mockTool) Name() string        { return t.name }
func (t *mockTool) Description() string { return t.description }
func (t *mockTool) Schema() core.ToolSchema {
	return core.ToolSchema{JSONSchema: t.schema}
}

func TestMapResponseCitations(t *testing.T) {
	resp := &perplexityResponse{
		ID:    "resp-cite",
		Model: "sonar",
		Choices: []perplexityChoice{
			{
				Index: 0,
				Message: &perplexityRespMsg{
					Role:    "assistant",
					Content: "Paris is the capital of France.",
				},
			},
		},
		Citations: []string{
			"https://en.wikipedia.org/wiki/Paris",
			"https://www.britannica.com/place/Paris-France",
		},
	}

	result, err := mapResponse(resp)
	if err != nil {
		t.Fatalf("mapResponse() error = %v", err)
	}

	if len(result.Citations) != 2 {
		t.Fatalf("Citations length = %d, want 2", len(result.Citations))
	}
	if result.Citations[0] != "https://en.wikipedia.org/wiki/Paris" {
		t.Errorf("Citations[0] = %q, want wikipedia URL", result.Citations[0])
	}
	if result.Citations[1] != "https://www.britannica.com/place/Paris-France" {
		t.Errorf("Citations[1] = %q, want britannica URL", result.Citations[1])
	}
	if !result.HasCitations() {
		t.Error("HasCitations() = false, want true")
	}
}

func TestMapResponseNoCitations(t *testing.T) {
	resp := &perplexityResponse{
		ID:    "resp-nocite",
		Model: "sonar",
		Choices: []perplexityChoice{
			{Index: 0, Message: &perplexityRespMsg{Role: "assistant", Content: "hi"}},
		},
	}

	result, err := mapResponse(resp)
	if err != nil {
		t.Fatalf("mapResponse() error = %v", err)
	}
	if result.HasCitations() {
		t.Error("HasCitations() = true for response without citations")
	}
}

func TestBuildRequestSearchOptions(t *testing.T) {
	req := &core.ChatRequest{
		Model:    "sonar",
		Messages: []core.Message{{Role: core.RoleUser, Content: "Latest Go release"}},
		SearchOptions: &core.SearchOptions{
			SearchDomainFilter: []string{"go.dev", "-example.com"},
			Recency:            core.SearchRecencyMonth,
			Mode:               core.SearchModeAcademic,
		},
	}

	pReq := buildRequest(req, false)

	if len(pReq.SearchDomainFilter) != 2 {
		t.Fatalf("SearchDomainFilter length = %d, want 2", len(pReq.SearchDomainFilter))
	}
	if pReq.SearchDomainFilter[0] != "go.dev" || pReq.SearchDomainFilter[1] != "-example.com" {
		t.Errorf("SearchDomainFilter = %v, want [go.dev -example.com]", pReq.SearchDomainFilter)
	}
	if pReq.SearchRecencyFilter != "month" {
		t.Errorf("SearchRecencyFilter = %q, want month", pReq.SearchRecencyFilter)
	}
	if pReq.SearchMode != "academic" {
		t.Errorf("SearchMode = %q, want academic", pReq.SearchMode)
	}
}

func TestBuildRequestNoSearchOptions(t *testing.T) {
	req := &core.ChatRequest{
		Model:    "sonar",
		Messages: []core.Message{{Role: core.RoleUser, Content: "Hi"}},
	}

	pReq := buildRequest(req, false)

	if pReq.SearchDomainFilter != nil {
		t.Errorf("SearchDomainFilter = %v, want nil", pReq.SearchDomainFilter)
	}
	if pReq.SearchRecencyFilter != "" {
		t.Errorf("SearchRecencyFilter = %q, want empty", pReq.SearchRecencyFilter)
	}
	if pReq.SearchMode != "" {
		t.Errorf("SearchMode = %q, want empty", pReq.SearchMode)
	}
}
