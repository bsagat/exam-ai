package ai

import (
	"encoding/json"
	"exam-ai/internal/model"
	"fmt"
	"os"

	"github.com/jung-kurt/gofpdf"
)

var DisciplineName string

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
	pdf.CellFormat(190, 10, DisciplineName, "B", 1, "C", false, 0, "")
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

// Берет массив билетов, каждые три вопроса создает нумерацию билета
func ConvertJSONToPDFV2(jsonPath string, pdfPath string, fontPath string) error {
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
	pdf.CellFormat(190, 10, DisciplineName, "B", 1, "C", false, 0, "")
	pdf.Ln(10)

	for i, item := range data.Results {

		// Каждый 3 вопрос = новый билет
		if i%3 == 0 {
			biletNumber := (i / 3) + 1

			pdf.SetFont("CustomFont", "", 14)
			pdf.SetTextColor(180, 0, 0)

			pdf.CellFormat(
				190,
				10,
				fmt.Sprintf("№ %d билет", biletNumber),
				"",
				1,
				"C",
				false,
				0,
				"",
			)

			pdf.Ln(3)
		}

		// Номер вопроса внутри билета
		questionNumber := (i % 3) + 1

		// Вопрос
		pdf.SetFont("CustomFont", "", 12)
		pdf.SetTextColor(0, 51, 102)

		pdf.MultiCell(
			190,
			7,
			fmt.Sprintf("%d. %s", questionNumber, item.Question),
			"",
			"L",
			false,
		)

		// Ответ
		pdf.SetFont("CustomFont", "", 11)
		pdf.SetTextColor(0, 0, 0)

		pdf.MultiCell(
			190,
			6,
			item.Answer,
			"",
			"L",
			false,
		)

		pdf.Ln(4)

		// После каждого билета линия
		if (i+1)%3 == 0 {
			pdf.Line(10, pdf.GetY(), 200, pdf.GetY())
			pdf.Ln(8)
		}
	}

	return pdf.OutputFileAndClose(pdfPath)
}
