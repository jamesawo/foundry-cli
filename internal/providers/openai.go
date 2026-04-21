package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"foundry-memory/internal/models"
)

const defaultOpenAIModel = "gpt-4o-mini"

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type OpenAIProvider struct {
	apiKey string
	model  string
	client HTTPClient
	url    string
}

func NewOpenAIProviderFromEnv() (*OpenAIProvider, error) {
	apiKey := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	if apiKey == "" {
		return nil, errors.New("OPENAI_API_KEY is required")
	}

	model := strings.TrimSpace(os.Getenv("FOUNDRY_MEMORY_MODEL"))
	if model == "" {
		model = defaultOpenAIModel
	}

	return &OpenAIProvider{
		apiKey: apiKey,
		model:  model,
		client: &http.Client{Timeout: 60 * time.Second},
		url:    "https://api.openai.com/v1/chat/completions",
	}, nil
}

type chatCompletionRequest struct {
	Model          string         `json:"model"`
	Temperature    float64        `json:"temperature"`
	ResponseFormat responseFormat `json:"response_format"`
	Messages       []chatMessage  `json:"messages"`
}

type responseFormat struct {
	Type string `json:"type"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (p *OpenAIProvider) Classify(ctx context.Context, input string) (models.ClassificationResult, error) {
	requestBody := chatCompletionRequest{
		Model:          p.model,
		Temperature:    0,
		ResponseFormat: responseFormat{Type: "json_object"},
		Messages: []chatMessage{
			{Role: "system", Content: classificationPrompt},
			{Role: "user", Content: input},
		},
	}

	payload, err := json.Marshal(requestBody)
	if err != nil {
		return models.ClassificationResult{}, fmt.Errorf("marshal openai request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(payload))
	if err != nil {
		return models.ClassificationResult{}, fmt.Errorf("create openai request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return models.ClassificationResult{}, fmt.Errorf("call openai: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return models.ClassificationResult{}, fmt.Errorf("read openai response: %w", err)
	}

	var completion chatCompletionResponse
	if err := json.Unmarshal(body, &completion); err != nil {
		return models.ClassificationResult{}, fmt.Errorf("decode openai response: %w", err)
	}

	if resp.StatusCode >= http.StatusBadRequest {
		if completion.Error != nil && completion.Error.Message != "" {
			return models.ClassificationResult{}, fmt.Errorf("openai error: %s", completion.Error.Message)
		}
		return models.ClassificationResult{}, fmt.Errorf("openai error: status %d", resp.StatusCode)
	}

	if len(completion.Choices) == 0 {
		return models.ClassificationResult{}, errors.New("openai response contained no choices")
	}

	return parseClassificationJSON(completion.Choices[0].Message.Content)
}

func parseClassificationJSON(raw string) (models.ClassificationResult, error) {
	var result models.ClassificationResult
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&result); err != nil {
		return models.ClassificationResult{}, fmt.Errorf("decode classification json: %w", err)
	}

	if result.Semantic == nil {
		result.Semantic = []string{}
	}
	if result.Episodic == nil {
		result.Episodic = []string{}
	}
	if result.Procedural == nil {
		result.Procedural = []string{}
	}
	if result.Discard == nil {
		result.Discard = []string{}
	}

	return result, nil
}

const classificationPrompt = `You classify raw notes into structured memory.
Return strict JSON only with this exact shape:
{
  "semantic": [],
  "episodic": [],
  "procedural": [],
  "discard": []
}

Rules:
- semantic: stable truths, preferences, durable facts
- episodic: events, milestones, decisions, outcomes
- procedural: reusable rules, workflows, heuristics
- discard: noise, duplicates, or meaningless content
- Every item must be a concise string
- Do not include markdown code fences
- Do not include any keys other than semantic, episodic, procedural, discard`
