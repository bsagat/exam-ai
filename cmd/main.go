package main

import (
	"encoding/json"
	"exam-ai/internal/ai"
	"exam-ai/internal/config"
	"exam-ai/internal/model"
	"fmt"
	"log"
	"os"

	util "exam-ai/internal/utils"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	questionsData, err := os.ReadFile("questions.json")
	if err != nil {
		log.Fatal(err)
	}

	var questions []string

	if err := json.Unmarshal(questionsData, &questions); err != nil {
		log.Fatal(err)
	}

	batches := util.SplitIntoBatches(questions, cfg.BatchSize)

	client := ai.NewClient(
		cfg.BaseURL,
		cfg.Model,
		cfg.APIKeys,
		cfg.RequestTimeoutSeconds,
	)

	processor := ai.NewProcessor(client)

	var allResults []model.Result

	for i, batch := range batches {
		fmt.Printf("Processing batch %d/%d\n", i+1, len(batches))

		result, err := processor.ProcessBatch(batch)
		if err != nil {
			log.Printf("batch failed: %v", err)
			continue
		}

		allResults = append(allResults, result.Results...)
	}

	output := model.ParsedResponse{
		Results: allResults,
	}

	finalJSON, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile("answers.json", finalJSON, 0644); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Done. Saved to answers.json")
}
