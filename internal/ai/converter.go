package ai

import (
	"encoding/json"
	"exam-ai/internal/model"
	"fmt"
	"os"

	"github.com/jung-kurt/gofpdf"
)

func ConvertJSONToPDF(jsonPath string, pdfPath string, fontPath string) error {
	file, err := os.ReadFile(jsonPath)
	if err != nil {
		return fmt.Errorf("файлды оқу мүмкін емес: %v", err)
	}

	var data model.ParsedResponse
	if err := json.Unmarshal(file, &data); err != nil {
		return fmt.Errorf("JSON парсинг қатесі: %v", err)
	}

	pdf := gofpdf.New("P", "mm", "A4", "")

	pdf.AddUTF8Font("CustomFont", "", fontPath)
	pdf.AddPage()

	pdf.SetFont("CustomFont", "", 16)
	pdf.CellFormat(190, 10, "Цифрлық байланыс теориясы", "B", 1, "C", false, 0, "")
	pdf.Ln(10)

	for _, item := range data.Results {
		pdf.SetFont("CustomFont", "", 12)
		pdf.SetTextColor(0, 51, 102)
		pdf.MultiCell(190, 7, "Сұрақ: "+item.Question, "", "L", false)

		pdf.SetFont("CustomFont", "", 11)
		pdf.SetTextColor(0, 0, 0)
		pdf.MultiCell(190, 6, item.Answer, "", "L", false)

		pdf.Ln(5)
		pdf.Line(10, pdf.GetY(), 200, pdf.GetY())
		pdf.Ln(5)
	}

	return pdf.OutputFileAndClose(pdfPath)
}
