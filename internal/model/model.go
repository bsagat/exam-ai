package model

type AIRequest struct {
	Contents []Content `json:"contents"`
}

type Content struct {
	Parts []Part `json:"parts"`
}

type Part struct {
	Text string `json:"text"`
}

type AIResponse struct {
	Candidates []Candidate `json:"candidates"`
}

type Candidate struct {
	Content ContentResponse `json:"content"`
}

type ContentResponse struct {
	Parts []Part `json:"parts"`
}

type Result struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type ParsedResponse struct {
	Results []Result `json:"results"`
}
