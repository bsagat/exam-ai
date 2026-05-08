package main

import (
	"exam-ai/internal/ai"
	"fmt"
)

func main() {
	fmt.Println("started")
	err := ai.ConvertJSONToPDF("answers.json", "output.pdf", "arial.ttf")
	if err != nil {
		fmt.Println("Қате орын алды:", err)
	} else {
		fmt.Println("PDF сәтті жасалды!")
	}
}

// func main() {
// 	cfg, err := config.Load("config.yaml")
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	questionsData, err := os.ReadFile("questions.json")
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	var questions []string

// 	if err := json.Unmarshal(questionsData, &questions); err != nil {
// 		log.Fatal(err)
// 	}

// 	batches := util.SplitIntoBatches(questions, cfg.BatchSize)

// 	client := ai.NewClient(
// 		cfg.BaseURL,
// 		cfg.Model,
// 		cfg.APIKeys,
// 		cfg.RequestTimeoutSeconds,
// 	)

// 	processor := ai.NewProcessor(client)

// 	var allResults []model.Result

// 	for i, batch := range batches {
// 		fmt.Printf("Processing batch %d/%d\n", i+1, len(batches))

// 		result, err := processor.ProcessBatch(batch)
// 		if err != nil {
// 			log.Printf("batch failed: %v", err)
// 			continue
// 		}

// 		allResults = append(allResults, result.Results...)
// 	}

// 	output := model.ParsedResponse{
// 		Results: allResults,
// 	}

// 	finalJSON, err := json.MarshalIndent(output, "", "  ")
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	if err := os.WriteFile("answers.json", finalJSON, 0644); err != nil {
// 		log.Fatal(err)
// 	}

// 	err = ai.ConvertJSONToPDF("answers.json", "output.pdf", "arial.ttf")
// 	if err != nil {
// 		fmt.Println("Қате орын алды:", err)
// 	} else {
// 		fmt.Println("PDF сәтті жасалды!")
// 	}

// 	fmt.Println("Done. Saved to answers.json")
// }
