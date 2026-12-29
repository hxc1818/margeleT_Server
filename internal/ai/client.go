package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"
)

// Client calls an OpenAI-compatible HTTP endpoint when OPENAI_API_KEY is configured,
// and falls back to deterministic local handling when unconfigured.
type Client struct {
	baseURL string
	apiKey  string
	model   string
	http    *http.Client
}

// NewClientFromEnv constructs an AI client from OPENAI_BASE_URL, OPENAI_API_KEY, and OPENAI_MODEL.
func NewClientFromEnv() *Client {
	base := strings.TrimRight(os.Getenv("OPENAI_BASE_URL"), "/")
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	model := os.Getenv("OPENAI_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}
	return &Client{
		baseURL: base,
		apiKey:  os.Getenv("OPENAI_API_KEY"),
		model:   model,
		http:    &http.Client{Timeout: 15 * time.Second},
	}
}

// Configured reports whether an external OpenAI-compatible API key is present.
func (c *Client) Configured() bool {
	return c != nil && c.apiKey != ""
}

// Translate translates text into toLang using the configured LLM or local passthrough fallback.
func (c *Client) Translate(ctx context.Context, text, toLang string) (string, error) {
	if !c.Configured() || strings.TrimSpace(text) == "" {
		return text, nil
	}
	prompt := fmt.Sprintf("Translate the following message into %s. Return only the translated text:\n\n%s", toLang, text)
	out, err := c.chatCompletion(ctx, "You are a precise translator.", prompt)
	if err != nil {
		return text, nil
	}
	return out, nil
}

// Compose rewrites or styles text according to a tone/prompt.
func (c *Client) Compose(ctx context.Context, tonePrompt, text string) (string, error) {
	if !c.Configured() {
		if strings.TrimSpace(text) == "" {
			return fmt.Sprintf("[AI Compose (%s)]: Ready to compose.", tonePrompt), nil
		}
		return text, nil
	}
	out, err := c.chatCompletion(ctx, "Rewrite the user's message following the requested tone. Output only the rewritten text.", fmt.Sprintf("Tone: %s\n\nText:\n%s", tonePrompt, text))
	if err != nil {
		return text, nil
	}
	return out, nil
}

// Transcribe converts audio bytes to text using OpenAI Whisper-compatible /audio/transcriptions or local fallback.
func (c *Client) Transcribe(ctx context.Context, fileName string, audioBytes []byte) (string, error) {
	if !c.Configured() || len(audioBytes) == 0 {
		return "[Audio transcription unavailable: configure OPENAI_API_KEY]", nil
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", fileName)
	if err != nil {
		return "", err
	}
	if _, err := fw.Write(audioBytes); err != nil {
		return "", err
	}
	_ = mw.WriteField("model", "whisper-1")
	_ = mw.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/audio/transcriptions", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := c.http.Do(req)
	if err != nil {
		return "[Audio transcription failed]", nil
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "[Audio transcription unavailable]", nil
	}
	var parsed struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil || parsed.Text == "" {
		return "[Audio transcription empty]", nil
	}
	return parsed.Text, nil
}

func (c *Client) chatCompletion(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	reqBody, _ := json.Marshal(map[string]any{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(reqBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("ai http %d: %s", resp.StatusCode, string(raw))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Choices) == 0 {
		return "", fmt.Errorf("ai invalid response")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}
