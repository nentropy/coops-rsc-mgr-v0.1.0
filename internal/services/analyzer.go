package services

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sashabaranov/go-openai"
	"github.com/yourorg/coopres-mvp/pkg/logger"
)

// AnalysisService handles LLM-powered system analysis
type AnalysisService struct {
	openaiClient *openai.Client
	logger       *logger.Logger
	version      string
}

// AnalysisReport represents a complete analysis report
type AnalysisReport struct {
	Timestamp       string                 `json:"timestamp"`
	Version         string                 `json:"version"`
	Project         string                 `json:"project"`
	Metrics         map[string]interface{} `json:"metrics"`
	Analysis        string                 `json:"analysis"`
	Recommendations []Recommendation       `json:"recommendations"`
	Performance     PerformanceAnalysis    `json:"performance"`
	Patterns        []Pattern              `json:"patterns"`
}

// Recommendation represents a system optimization recommendation
type Recommendation struct {
	Type        string `json:"type"`
	Priority    string `json:"priority"`
	Description string `json:"description"`
	Impact      string `json:"impact"`
	Effort      string `json:"effort"`
}

// PerformanceAnalysis represents performance metrics analysis
type PerformanceAnalysis struct {
	OverallScore    float64            `json:"overall_score"`
	Bottlenecks     []string           `json:"bottlenecks"`
	Utilization     map[string]float64 `json:"utilization"`
	EfficiencyTips  []string           `json:"efficiency_tips"`
}

// Pattern represents a detected usage pattern
type Pattern struct {
	Name        string  `json:"name"`
	Frequency   float64 `json:"frequency"`
	Description string  `json:"description"`
	Trend       string  `json:"trend"`
}

// NewAnalysisService creates a new analysis service
func NewAnalysisService(apiKey, version string, logger *logger.Logger) *AnalysisService {
	// Use environment variable with fallback
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}
	
	if apiKey == "" {
		logger.Warn("OpenAI API key not provided, analysis features will be disabled")
		return &AnalysisService{
			logger:  logger,
			version: version,
		}
	}
	
	client := openai.NewClient(apiKey)
	
	return &AnalysisService{
		openaiClient: client,
		logger:       logger,
		version:      version,
	}
}

// GenerateAnalysis generates a comprehensive system analysis using LLM
func (s *AnalysisService) GenerateAnalysis(ctx context.Context, systemMetrics map[string]interface{}) error {
	if s.openaiClient == nil {
		return fmt.Errorf("OpenAI client not initialized - API key required")
	}
	
	s.logger.Info("Starting system analysis generation")
	
	prompt := s.buildAnalysisPrompt(systemMetrics)
	
	resp, err := s.openaiClient.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model:       openai.GPT4,
		Temperature: 0.3, // Lower temperature for more consistent analysis
		Messages: []openai.ChatCompletionMessage{
			{
				Role: openai.ChatMessageRoleSystem,
				Content: `You are an expert systems analyst specializing in resource management systems. 
Your task is to analyze system metrics and provide actionable insights for optimization and scaling.
Please provide structured, data-driven analysis with specific recommendations.`,
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: prompt,
			},
		},
	})
	
	if err != nil {
		s.logger.Error("Failed to generate analysis with OpenAI", "error", err)
		return fmt.Errorf("failed to generate analysis: %w", err)
	}
	
	if len(resp.Choices) == 0 {
		return fmt.Errorf("no analysis response received from OpenAI")
	}
	
	analysisContent := resp.Choices[0].Message.Content
	
	// Parse the analysis and extract structured information
	report := s.buildAnalysisReport(systemMetrics, analysisContent)
	
	// Save the analysis report
	filename := fmt.Sprintf("%s-coopres-mvp-%s.json", 
		time.Now().Format("20060102-150405"), s.version)
	
	if err := s.saveAnalysis(filename, report); err != nil {
		s.logger.Error("Failed to save analysis report", "error", err, "filename", filename)
		return fmt.Errorf("failed to save analysis: %w", err)
	}
	
	s.logger.Info("Analysis report generated successfully", 
		"filename", filename,
		"recommendations_count", len(report.Recommendations),
	)
	
	return nil
}

// buildAnalysisPrompt creates a detailed prompt for the LLM analysis
func (s *AnalysisService) buildAnalysisPrompt(metrics map[string]interface{}) string {
	metricsJSON, _ := json.MarshalIndent(metrics, "", "  ")
	
	return fmt.Sprintf(`
Analyze the following resource management system metrics and provide comprehensive insights:

SYSTEM METRICS:
%s

Please provide a detailed analysis including:

1. PERFORMANCE ASSESSMENT:
   - Overall system health score (0-100)
   - Key performance indicators
   - Current bottlenecks or constraints

2. RESOURCE UTILIZATION PATTERNS:
   - Resource allocation trends
   - Usage patterns and peak periods
   - Efficiency metrics

3. IDENTIFIED ISSUES:
   - Current problems or inefficiencies
   - Potential risks or failure points
   - Resource conflicts or shortages

4. OPTIMIZATION RECOMMENDATIONS:
   - High-priority improvements (immediate impact)
   - Medium-priority optimizations (short-term)
   - Long-term strategic recommendations
   - For each recommendation, include:
     * Type (performance, capacity, architecture, etc.)
     * Priority (high, medium, low)
     * Expected impact
     * Implementation effort

5. SCALING CONSIDERATIONS:
   - Current capacity limits
   - Scaling triggers and thresholds
   - Growth projections based on current trends
   - Infrastructure scaling strategies

6. PATTERNS AND INSIGHTS:
   - Detected usage patterns
   - Trends over time
   - Anomalies or unusual behavior

Format your response as structured text with clear sections and bullet points.
Be specific and actionable in your recommendations.
`, string(metricsJSON))
}

// buildAnalysisReport creates a structured analysis report
func (s *AnalysisService) buildAnalysisReport(metrics map[string]interface{}, analysisContent string) *AnalysisReport {
	now := time.Now()
	
	report := &AnalysisReport{
		Timestamp: now.Format(time.RFC3339),
		Version:   s.version,
		Project:   "coopres-mvp",
		Metrics:   metrics,
		Analysis:  analysisContent,
	}
	
	// Extract recommendations from the analysis
	report.Recommendations = s.extractRecommendations(analysisContent)
	
	// Build performance analysis from metrics
	report.Performance = s.buildPerformanceAnalysis(metrics)
	
	// Detect patterns from metrics
	report.Patterns = s.detectPatterns(metrics)
	
	return report
}

// extractRecommendations extracts structured recommendations from analysis text
func (s *AnalysisService) extractRecommendations(analysisContent string) []Recommendation {
	var recommendations []Recommendation
	
	// Simple extraction logic - in production, you might use more sophisticated NLP
	lines := strings.Split(analysisContent, "\n")
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(strings.ToLower(line), "recommend") ||
		   strings.Contains(strings.ToLower(line), "should") ||
		   strings.Contains(strings.ToLower(line), "improve") {
			
			priority := "medium"
			if strings.Contains(strings.ToLower(line), "critical") ||
			   strings.Contains(strings.ToLower(line), "urgent") ||
			   strings.Contains(strings.ToLower(line), "high priority") {
				priority = "high"
			} else if strings.Contains(strings.ToLower(line), "low priority") ||
					  strings.Contains(strings.ToLower(line), "consider") {
				priority = "low"
			}
			
			recType := "general"
			if strings.Contains(strings.ToLower(line), "performance") {
				recType = "performance"
			} else if strings.Contains(strings.ToLower(line), "capacity") ||
					  strings.Contains(strings.ToLower(line), "resource") {
				recType = "capacity"
			} else if strings.Contains(strings.ToLower(line), "architecture") ||
					  strings.Contains(strings.ToLower(line), "design") {
				recType = "architecture"
			}
			
			if len(line) > 20 { // Filter out very short lines
				recommendations = append(recommendations, Recommendation{
					Type:        recType,
					Priority:    priority,
					Description: line,
					Impact:      "TBD", // Could be enhanced with more analysis
					Effort:      "TBD",
				})
			}
		}
	}
	
	// If no recommendations were extracted, add some default ones based on metrics
	if len(recommendations) == 0 {
		recommendations = s.generateBasicRecommendations(s.buildPerformanceAnalysis(map[string]interface{}{}))
	}
	
	return recommendations
}

// buildPerformanceAnalysis creates performance analysis from metrics
func (s *AnalysisService) buildPerformanceAnalysis(metrics map[string]interface{}) PerformanceAnalysis {
	analysis := PerformanceAnalysis{
		OverallScore:   75.0, // Default score
		Bottlenecks:    []string{},
		Utilization:    make(map[string]float64),
		EfficiencyTips: []string{},
	}
	
	// Calculate utilization from metrics
	if resourceStats, ok := metrics["resource_stats"].(map[string]int); ok {
		total := 0
		allocated := 0
		
		for status, count := range resourceStats {
			total += count
			if status == "allocated" {
				allocated += count
			}
		}
		
		if total > 0 {
			utilization := float64(allocated) / float64(total) * 100
			analysis.Utilization["resources"] = utilization
			
			// Adjust overall score based on utilization
			if utilization > 90 {
				analysis.OverallScore = 60.0 // High utilization might indicate constraints
				analysis.Bottlenecks = append(analysis.Bottlenecks, "High resource utilization detected")
			} else if utilization < 30 {
				analysis.EfficiencyTips = append(analysis.EfficiencyTips, "Consider optimizing resource allocation for better utilization")
			}
		}
	}
	
	return analysis
}

// detectPatterns identifies patterns from metrics
func (s *AnalysisService) detectPatterns(metrics map[string]interface{}) []Pattern {
	var patterns []Pattern
	
	// Simple pattern detection - in production, this would be more sophisticated
	if resourceStats, ok := metrics["resource_stats"].(map[string]int); ok {
		available := resourceStats["available"]
		allocated := resourceStats["allocated"]
		total := available + allocated
		
		if total > 0 {
			allocationRate := float64(allocated) / float64(total)
			
			if allocationRate > 0.8 {
				patterns = append(patterns, Pattern{
					Name:        "High Allocation Pattern",
					Frequency:   allocationRate,
					Description: "System shows high resource allocation rates",
					Trend:       "increasing",
				})
			}
			
			if allocationRate < 0.3 {
				patterns = append(patterns, Pattern{
					Name:        "Low Utilization Pattern",
					Frequency:   1 - allocationRate,
					Description: "System shows low resource utilization",
					Trend:       "stable",
				})
			}
		}
	}
	
	return patterns
}

// generateBasicRecommendations generates basic recommendations when none are extracted
func (s *AnalysisService) generateBasicRecommendations(performance PerformanceAnalysis) []Recommendation {
	recommendations := []Recommendation{
		{
			Type:        "monitoring",
			Priority:    "high",
			Description: "Implement comprehensive monitoring and alerting for resource thresholds",
			Impact:      "Improved system reliability and faster issue detection",
			Effort:      "Medium",
		},
		{
			Type:        "optimization",
			Priority:    "medium",
			Description: "Review and optimize resource allocation algorithms for better efficiency",
			Impact:      "Reduced resource waste and improved performance",
			Effort:      "High",
		},
	}
	
	if performance.OverallScore < 70 {
		recommendations = append(recommendations, Recommendation{
			Type:        "performance",
			Priority:    "high",
			Description: "Address performance bottlenecks identified in system analysis",
			Impact:      "Significant performance improvement",
			Effort:      "High",
		})
	}
	
	return recommendations
}

// saveAnalysis saves the analysis report to a file
func (s *AnalysisService) saveAnalysis(filename string, report *AnalysisReport) error {
	// Ensure analysis directory exists
	analysisDir := "analysis"
	if err := os.MkdirAll(analysisDir, 0755); err != nil {
		return fmt.Errorf("failed to create analysis directory: %w", err)
	}
	
	filepath := filepath.Join(analysisDir, filename)
	
	// Marshal to JSON with indentation
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal analysis report: %w", err)
	}
	
	// Write to file
	if err := os.WriteFile(filepath, data, 0644); err != nil {
		return fmt.Errorf("failed to write analysis file: %w", err)
	}
	
	s.logger.Info("Analysis report saved", "file", filepath, "size", len(data))
	return nil
}
