package exporter

import (
	"bytes"
	"fmt"
	"regexp"

	"github.com/worldbank/ai-coach/backend/internal/models"
	"github.com/xuri/excelize/v2"
)

// GenerateAnalysisExcel creates an Excel workbook with three sheets:
// 1. Analysis Report - Complete AI analysis with all scores and feedback
// 2. Blank Template - Empty template for manual scoring
// 3. Comparison - Side-by-side comparison of AI vs Human scores
func GenerateAnalysisExcel(analysis *models.Analysis, user *models.User, recording *models.Recording) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	defer f.Close()

	// Create three sheets
	sheet1 := "AI Analysis Report"
	sheet2 := "Manual Scoring Template"
	sheet3 := "AI vs Human Comparison"

	// Rename default sheet to sheet1
	f.SetSheetName("Sheet1", sheet1)
	f.NewSheet(sheet2)
	f.NewSheet(sheet3)

	// Generate each sheet
	if err := generateAnalysisSheet(f, sheet1, analysis, user, recording); err != nil {
		return nil, fmt.Errorf("failed to generate analysis sheet: %v", err)
	}

	if err := generateBlankTemplateSheet(f, sheet2, user, recording); err != nil {
		return nil, fmt.Errorf("failed to generate template sheet: %v", err)
	}

	if err := generateComparisonSheet(f, sheet3, analysis, user, recording); err != nil {
		return nil, fmt.Errorf("failed to generate comparison sheet: %v", err)
	}

	// Write to buffer
	buf := new(bytes.Buffer)
	if err := f.Write(buf); err != nil {
		return nil, fmt.Errorf("failed to write excel to buffer: %v", err)
	}

	return buf, nil
}

// generateAnalysisSheet creates the AI Analysis Report sheet
func generateAnalysisSheet(f *excelize.File, sheetName string, analysis *models.Analysis, user *models.User, recording *models.Recording) error {
	// Header styling
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"4472C4"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})

	sectionStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 12},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"D9E1F2"}, Pattern: 1},
	})

	labelStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
	})

	// Title
	f.SetCellValue(sheetName, "A1", "TEACH Framework Analysis Report")
	f.SetCellStyle(sheetName, "A1", "D1", headerStyle)
	f.MergeCell(sheetName, "A1", "D1")

	// Metadata
	row := 3
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Teacher:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("%s %s", user.FirstName, user.LastName))
	row++
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Recording Title:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), *recording.Title)
	row++
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Subject:")
	if recording.Subject != nil {
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), *recording.Subject)
	}
	row++
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Grade Level:")
	if recording.GradeLevel != nil {
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), *recording.GradeLevel)
	}
	row++
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Overall Score:")
	if analysis.OverallScore != nil {
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("%.2f / 5.0", *analysis.OverallScore))
	}
	row += 2

	// TEACH Framework Scores
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "TEACH Framework Scores")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row), sectionStyle)
	f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row))
	row++

	// Table headers
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Element")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), "Score")
	f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), "Rationale")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), labelStyle)
	row++

	// Add each element
	elements := []struct {
		name      string
		score     *int
		behaviors models.JSONB
	}{
		{"Supportive Environment", analysis.SupportiveEnvironmentScore, analysis.SupportiveEnvironmentBehaviors},
		{"Positive Expectations", analysis.PositiveExpectationsScore, analysis.PositiveExpectationsBehaviors},
		{"Lesson Facilitation", analysis.LessonFacilitationScore, analysis.LessonFacilitationBehaviors},
		{"Checks Understanding", analysis.ChecksUnderstandingScore, analysis.ChecksUnderstandingBehaviors},
		{"Feedback", analysis.FeedbackScore, analysis.FeedbackBehaviors},
		{"Critical Thinking", analysis.CriticalThinkingScore, analysis.CriticalThinkingBehaviors},
		{"Autonomy", analysis.AutonomyScore, analysis.AutonomyBehaviors},
		{"Perseverance", analysis.PerseveranceScore, analysis.PerseveranceBehaviors},
		{"Social & Collaborative", analysis.SocialCollaborativeScore, analysis.SocialCollaborativeBehaviors},
	}

	for _, elem := range elements {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), elem.name)
		if elem.score != nil {
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), *elem.score)
		} else {
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), "N/A")
		}

		// Extract rationale from behaviors JSONB
		if rationale, ok := elem.behaviors["rationale"].(string); ok {
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), stripMarkdown(rationale))
		}
		row++
	}

	row++

	// Qualitative Feedback
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Qualitative Feedback")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row), sectionStyle)
	f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row))
	row++

	if analysis.Summary != nil {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Summary:")
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), labelStyle)
		row++
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), stripMarkdown(*analysis.Summary))
		f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row))
		row += 2
	}

	// Strengths
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Strengths:")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), labelStyle)
	row++
	for _, strength := range analysis.Strengths {
		if str, ok := strength.(string); ok {
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "• "+stripMarkdown(str))
			f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row))
			row++
		}
	}
	row++

	// Areas for Improvement
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Areas for Improvement:")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), labelStyle)
	row++
	for _, area := range analysis.AreasForImprovement {
		if str, ok := area.(string); ok {
			f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "• "+stripMarkdown(str))
			f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row))
			row++
		}
	}
	row++

	// Recommendations
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Recommendations:")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), labelStyle)
	row++
	for _, rec := range analysis.Recommendations {
		if recMap, ok := rec.(map[string]interface{}); ok {
			if title, ok := recMap["title"].(string); ok {
				f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "• "+stripMarkdown(title))
				f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), labelStyle)
				row++
				if desc, ok := recMap["description"].(string); ok {
					f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "  "+stripMarkdown(desc))
					f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row))
					row++
				}
			}
		}
	}

	// Set column widths
	f.SetColWidth(sheetName, "A", "A", 25)
	f.SetColWidth(sheetName, "B", "B", 12)
	f.SetColWidth(sheetName, "C", "D", 50)

	return nil
}

// generateBlankTemplateSheet creates an empty template for manual scoring
func generateBlankTemplateSheet(f *excelize.File, sheetName string, user *models.User, recording *models.Recording) error {
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"70AD47"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})

	sectionStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 12},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"E2EFDA"}, Pattern: 1},
	})

	labelStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
	})

	// Title
	f.SetCellValue(sheetName, "A1", "Manual Scoring Template")
	f.SetCellStyle(sheetName, "A1", "D1", headerStyle)
	f.MergeCell(sheetName, "A1", "D1")

	// Instructions
	row := 3
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Instructions: Please score each element from 1-5 and provide your rationale.")
	f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row))
	row += 2

	// Metadata
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Teacher:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("%s %s", user.FirstName, user.LastName))
	row++
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Recording Title:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), *recording.Title)
	row += 2

	// TEACH Framework Scores
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "TEACH Framework Scores")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row), sectionStyle)
	f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row))
	row++

	// Table headers
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Element")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), "Your Score (1-5)")
	f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), "Your Rationale")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), labelStyle)
	row++

	// Add each element with empty cells
	elements := []string{
		"Supportive Environment",
		"Positive Expectations",
		"Lesson Facilitation",
		"Checks Understanding",
		"Feedback",
		"Critical Thinking",
		"Autonomy",
		"Perseverance",
		"Social & Collaborative",
	}

	for _, elem := range elements {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), elem)
		// Leave B and C empty for manual input
		row++
	}

	row++

	// Overall Score
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Overall Score:")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), labelStyle)
	row += 2

	// Qualitative Feedback section
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Your Qualitative Feedback")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row), sectionStyle)
	f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row))
	row++

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Summary:")
	row += 3

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Strengths:")
	row += 3

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Areas for Improvement:")
	row += 3

	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Recommendations:")

	// Set column widths
	f.SetColWidth(sheetName, "A", "A", 25)
	f.SetColWidth(sheetName, "B", "B", 20)
	f.SetColWidth(sheetName, "C", "D", 50)

	return nil
}

// generateComparisonSheet creates a side-by-side comparison of AI vs Human scores
func generateComparisonSheet(f *excelize.File, sheetName string, analysis *models.Analysis, user *models.User, recording *models.Recording) error {
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"FFC000"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})

	sectionStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 12},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"FFF2CC"}, Pattern: 1},
	})

	labelStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
	})

	// Title
	f.SetCellValue(sheetName, "A1", "AI vs Human Scoring Comparison")
	f.SetCellStyle(sheetName, "A1", "E1", headerStyle)
	f.MergeCell(sheetName, "A1", "E1")

	// Metadata
	row := 3
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Teacher:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("%s %s", user.FirstName, user.LastName))
	row++
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Recording Title:")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), *recording.Title)
	row += 2

	// TEACH Framework Comparison
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "TEACH Framework Comparison")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row), sectionStyle)
	f.MergeCell(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row))
	row++

	// Table headers
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Element")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), "AI Score")
	f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), "Human Score")
	f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), "Difference")
	f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), "Notes")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row), labelStyle)
	row++

	// Add each element
	elements := []struct {
		name  string
		score *int
	}{
		{"Supportive Environment", analysis.SupportiveEnvironmentScore},
		{"Positive Expectations", analysis.PositiveExpectationsScore},
		{"Lesson Facilitation", analysis.LessonFacilitationScore},
		{"Checks Understanding", analysis.ChecksUnderstandingScore},
		{"Feedback", analysis.FeedbackScore},
		{"Critical Thinking", analysis.CriticalThinkingScore},
		{"Autonomy", analysis.AutonomyScore},
		{"Perseverance", analysis.PerseveranceScore},
		{"Social & Collaborative", analysis.SocialCollaborativeScore},
	}

	startRow := row
	for _, elem := range elements {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), elem.name)
		if elem.score != nil {
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), *elem.score)
		} else {
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), "N/A")
		}
		// Human score column left empty for manual input
		// Difference formula
		if elem.score != nil {
			f.SetCellFormula(sheetName, fmt.Sprintf("D%d", row),
				fmt.Sprintf("IF(ISNUMBER(C%d),C%d-B%d,\"\")", row, row, row))
		}
		row++
	}

	row++

	// Overall Score Comparison
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Overall Score")
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), labelStyle)
	if analysis.OverallScore != nil {
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), fmt.Sprintf("%.2f", *analysis.OverallScore))
	}
	// Formula to calculate human overall score as average
	// Use IFERROR to handle #DIV/0! when no scores are entered yet
	f.SetCellFormula(sheetName, fmt.Sprintf("C%d", row),
		fmt.Sprintf("IFERROR(AVERAGE(C%d:C%d), \"\")", startRow, startRow+8))
	f.SetCellFormula(sheetName, fmt.Sprintf("D%d", row),
		fmt.Sprintf("IF(ISNUMBER(C%d),C%d-B%d,\"\")", row, row, row))

	// Set column widths
	f.SetColWidth(sheetName, "A", "A", 25)
	f.SetColWidth(sheetName, "B", "D", 15)
	f.SetColWidth(sheetName, "E", "E", 40)

	return nil
}

// stripMarkdown removes common markdown formatting from text
func stripMarkdown(text string) string {
	// Bold **text**
	reBold := regexp.MustCompile(`\*\*(.*?)\*\*`)
	text = reBold.ReplaceAllString(text, "$1")

	// Italic *text* - excluding list bullets at start of line
	reItalic := regexp.MustCompile(`([^*]|^)\*(.*?)\*`)
	text = reItalic.ReplaceAllString(text, "$1$2")

	// Bold __text__
	reBoldUnderscore := regexp.MustCompile(`__(.*?)__`)
	text = reBoldUnderscore.ReplaceAllString(text, "$1")

	// Italic _text_
	reItalicUnderscore := regexp.MustCompile(`_(.*?)_`)
	text = reItalicUnderscore.ReplaceAllString(text, "$1")

	return text
}
