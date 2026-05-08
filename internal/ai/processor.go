package ai

import (
	"encoding/json"
	"fmt"
	"strings"

	"exam-ai/internal/model"
)

type Processor struct {
	client *Client
}

func NewProcessor(client *Client) *Processor {
	return &Processor{client: client}
}

func (p *Processor) ProcessBatch(questions []string) (*model.ParsedResponse, error) {
	questionsJSON, err := json.Marshal(questions)
	if err != nil {
		return nil, err
	}

	fullPrompt := strings.TrimSpace(SystemPrompt) + "\n\nQuestions:\n" + string(questionsJSON)

	response, err := p.client.Send(fullPrompt)
	if err != nil {
		return nil, err
	}

	if len(response.Candidates) == 0 {
		return nil, fmt.Errorf("empty candidates")
	}

	if len(response.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty content")
	}

	text := response.Candidates[0].Content.Parts[0].Text

	var parsed model.ParsedResponse

	if err := json.Unmarshal([]byte(text), &parsed); err != nil {
		return nil, fmt.Errorf("failed parse AI JSON: %w", err)
	}

	return &parsed, nil
}