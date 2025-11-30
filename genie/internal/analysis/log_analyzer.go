package analysis

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/lena043/toyproject/genie/internal/loki"
)

type AnalysisResult struct {
	Summary        string
	ErrorCount     int
	PanicCount     int
	FatalCount     int
	ErrorSamples   []string
	Recommendation string
}

func AnalyzeLogs(entries []loki.LogEntry) *AnalysisResult {
	result := &AnalysisResult{
		ErrorSamples: []string{},
	}

	// Regular expressions for error patterns
	errorPatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)error`),
		regexp.MustCompile(`(?i)exception`),
		regexp.MustCompile(`(?i)failed`),
	}
	panicPattern := regexp.MustCompile(`(?i)panic`)
	fatalPattern := regexp.MustCompile(`(?i)fatal`)

	errorLines := make(map[string]bool)

	for _, entry := range entries {
		line := entry.Line

		// Check for panic
		if panicPattern.MatchString(line) {
			result.PanicCount++
			if len(result.ErrorSamples) < 5 {
				result.ErrorSamples = append(result.ErrorSamples, fmt.Sprintf("[PANIC] %s", line))
			}
		}

		// Check for fatal
		if fatalPattern.MatchString(line) {
			result.FatalCount++
			if len(result.ErrorSamples) < 5 {
				result.ErrorSamples = append(result.ErrorSamples, fmt.Sprintf("[FATAL] %s", line))
			}
		}

		// Check for errors
		for _, pattern := range errorPatterns {
			if pattern.MatchString(line) && !errorLines[line] {
				result.ErrorCount++
				errorLines[line] = true
				if len(result.ErrorSamples) < 5 {
					result.ErrorSamples = append(result.ErrorSamples, fmt.Sprintf("[ERROR] %s", line))
				}
				break
			}
		}
	}

	// Generate summary
	result.Summary = generateSummary(result)
	result.Recommendation = generateRecommendation(result)

	return result
}

func generateSummary(result *AnalysisResult) string {
	var parts []string

	if result.PanicCount > 0 {
		parts = append(parts, fmt.Sprintf("🚨 Panic 발생: %d건", result.PanicCount))
	}
	if result.FatalCount > 0 {
		parts = append(parts, fmt.Sprintf("💀 Fatal 에러: %d건", result.FatalCount))
	}
	if result.ErrorCount > 0 {
		parts = append(parts, fmt.Sprintf("⚠️ 에러: %d건", result.ErrorCount))
	}

	if len(parts) == 0 {
		return "✅ 특이사항 없음"
	}

	return strings.Join(parts, "\n")
}

func generateRecommendation(result *AnalysisResult) string {
	if result.PanicCount > 0 {
		return "즉시 확인이 필요합니다. Pod가 재시작되었을 가능성이 있습니다."
	}
	if result.FatalCount > 0 {
		return "치명적인 에러가 발생했습니다. 즉시 조치가 필요합니다."
	}
	if result.ErrorCount > 10 {
		return "다수의 에러가 발생했습니다. 로그를 상세히 확인해주세요."
	}
	if result.ErrorCount > 0 {
		return "일부 에러가 발생했습니다. 모니터링이 필요합니다."
	}
	return "정상 동작 중입니다."
}
