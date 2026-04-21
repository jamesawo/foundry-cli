package providers

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) Do(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestOpenAIProviderClassify(t *testing.T) {
	provider := &OpenAIProvider{
		apiKey: "test-key",
		model:  "test-model",
		url:    "https://example.com",
		client: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			body := `{"choices":[{"message":{"content":"{\"semantic\":[\"stable fact\"],\"episodic\":[],\"procedural\":[\"repeat workflow\"],\"discard\":[\"noise\"]}"}}]}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	result, err := provider.Classify(context.Background(), "raw notes")
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Semantic) != 1 || result.Semantic[0] != "stable fact" {
		t.Fatalf("unexpected semantic result: %#v", result.Semantic)
	}
	if len(result.Procedural) != 1 || result.Procedural[0] != "repeat workflow" {
		t.Fatalf("unexpected procedural result: %#v", result.Procedural)
	}
}
