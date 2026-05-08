package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"exam-ai/internal/model"
)

type Client struct {
	baseURL string
	model   string
	apiKeys []string
	index   int
	http    *http.Client
}

func NewClient(baseURL, model string, apiKeys []string, timeout int) *Client {
	return &Client{
		baseURL: baseURL,
		model:   model,
		apiKeys: apiKeys,
		http: &http.Client{
			Timeout: time.Duration(timeout) * time.Second,
		},
	}
}

func (c *Client) currentToken() string {
	return c.apiKeys[c.index]
}

func (c *Client) rotateToken() {
	c.index++

	if c.index >= len(c.apiKeys) {
		c.index = 0
	}
}

func (c *Client) Send(prompt string) (*model.AIResponse, error) {
	requestBody := model.AIRequest{
		Contents: []model.Content{
			{
				Parts: []model.Part{
					{Text: prompt},
				},
			},
		},
	}

	body, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	for i := 0; i < len(c.apiKeys); i++ {
		url := fmt.Sprintf(
			"%s/%s:generateContent?key=%s",
			c.baseURL,
			c.model,
			c.currentToken(),
		)

		req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
		if err != nil {
			return nil, err
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := c.http.Do(req)
		if err != nil {
			c.rotateToken()
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusUnauthorized {
			resp.Body.Close()
			c.rotateToken()
			continue
		}

		defer resp.Body.Close()

		responseBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}

		var aiResp model.AIResponse

		if err := json.Unmarshal(responseBytes, &aiResp); err != nil {
			return nil, err
		}

		return &aiResp, nil
	}

	return nil, fmt.Errorf("all tokens exhausted")
}