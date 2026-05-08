package ai

import (
	"bytes"
	"encoding/json"
	"errors"
	"exam-ai/internal/model"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

const (
	maxRetries = 5
)

type Client struct {
	baseURL string
	model   string
	apiKeys []string
	index   int
	http    *http.Client
}

type ErrorResponse struct {
	Error struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
		Details []struct {
			Type       string `json:"@type"`
			RetryDelay string `json:"retryDelay,omitempty"`
		} `json:"details"`
	} `json:"error"`
}

func NewClient(
	baseURL string,
	model string,
	apiKeys []string,
	timeout int,
) *Client {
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
	old := c.index

	c.index++

	if c.index >= len(c.apiKeys) {
		c.index = 0
	}

	log.Printf(
		"[TOKEN] rotated token %d -> %d",
		old,
		c.index,
	)
}

func (c *Client) Send(prompt string) (*model.AIResponse, error) {
	requestBody := model.AIRequest{
		Contents: []model.Content{
			{
				Parts: []model.Part{
					{
						Text: prompt,
					},
				},
			},
		},
	}

	body, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	for tokenAttempt := 0; tokenAttempt < len(c.apiKeys); tokenAttempt++ {
		token := c.currentToken()

		log.Printf(
			"[TOKEN] using token index=%d",
			c.index,
		)

		url := fmt.Sprintf(
			"%s/%s:generateContent",
			c.baseURL,
			c.model,
		)

		for retry := 0; retry < maxRetries; retry++ {
			log.Printf(
				"[REQUEST] token=%d retry=%d sending request",
				c.index,
				retry,
			)

			req, err := http.NewRequest(
				http.MethodPost,
				url,
				bytes.NewBuffer(body),
			)
			if err != nil {
				return nil, err
			}

			req.Header.Set(
				"Content-Type",
				"application/json",
			)
			req.Header.Set(
				"X-goog-api-key",
				token,
			)

			start := time.Now()

			resp, err := c.http.Do(req)

			duration := time.Since(start)

			if err != nil {
				log.Printf(
					"[ERROR] request failed: %v duration=%s",
					err,
					duration,
				)

				sleep := backoff(retry)

				log.Printf(
					"[RETRY] sleeping=%s",
					sleep,
				)

				time.Sleep(sleep)

				continue
			}

			responseBytes, err := io.ReadAll(resp.Body)
			resp.Body.Close()

			if err != nil {
				log.Printf(
					"[ERROR] failed reading response body: %v",
					err,
				)

				sleep := backoff(retry)

				time.Sleep(sleep)

				continue
			}

			log.Printf(
				"[RESPONSE] status=%d duration=%s bytes=%d",
				resp.StatusCode,
				duration,
				len(responseBytes),
			)

			log.Printf(
				"[BODY] %s",
				string(responseBytes),
			)

			// SUCCESS
			if resp.StatusCode >= 200 &&
				resp.StatusCode < 300 {

				var aiResp model.AIResponse

				if err := json.Unmarshal(
					responseBytes,
					&aiResp,
				); err != nil {

					log.Printf(
						"[ERROR] failed unmarshal AI response: %v",
						err,
					)

					return nil, err
				}

				log.Printf(
					"[SUCCESS] request completed successfully",
				)

				return &aiResp, nil
			}

			// RATE LIMIT
			if resp.StatusCode == http.StatusTooManyRequests {
				retryDelay := parseRetryDelay(responseBytes)

				if retryDelay > 0 {
					log.Printf(
						"[RATE LIMIT] parsed retry delay=%s",
						retryDelay,
					)

					time.Sleep(retryDelay)

					continue
				}

				sleep := backoff(retry)

				log.Printf(
					"[RATE LIMIT] fallback exponential backoff=%s",
					sleep,
				)

				time.Sleep(sleep)

				continue
			}

			// INVALID TOKEN
			if resp.StatusCode == http.StatusUnauthorized ||
				resp.StatusCode == http.StatusForbidden {

				log.Printf(
					"[TOKEN] invalid token index=%d status=%d",
					c.index,
					resp.StatusCode,
				)

				break
			}

			// SERVER ERROR
			if resp.StatusCode >= 500 {
				sleep := backoff(retry)

				log.Printf(
					"[SERVER ERROR] status=%d sleeping=%s",
					resp.StatusCode,
					sleep,
				)

				time.Sleep(sleep)

				continue
			}

			log.Printf(
				"[FAILED] unexpected status=%d",
				resp.StatusCode,
			)

			return nil, errors.New(string(responseBytes))
		}

		log.Printf(
			"[TOKEN] rotating token",
		)

		c.rotateToken()
	}

	return nil, fmt.Errorf("all tokens exhausted")
}

func parseRetryDelay(body []byte) time.Duration {
	var errResp ErrorResponse

	if err := json.Unmarshal(body, &errResp); err != nil {
		log.Printf(
			"[ERROR] failed parse retry delay response: %v",
			err,
		)

		return 0
	}

	for _, detail := range errResp.Error.Details {
		if detail.RetryDelay != "" {
			d, err := time.ParseDuration(detail.RetryDelay)
			if err == nil {
				return d + time.Second*2
			}
		}
	}

	return 0
}

func backoff(retry int) time.Duration {
	return time.Duration(1<<retry) * time.Second
}
