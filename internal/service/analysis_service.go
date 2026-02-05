package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"xhl_cpa_mini/internal/config"
	"xhl_cpa_mini/internal/model"
)

type AnalysisService struct {
	apiKey  string
	baseURL string
}

func NewAnalysisService() *AnalysisService {
	apiKey := os.Getenv("OPENAI_API_KEY")
	baseURL := os.Getenv("OPENAI_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	return &AnalysisService{
		apiKey:  apiKey,
		baseURL: baseURL,
	}
}

// AnalyzeNews performs AI analysis on a news article
func (s *AnalysisService) AnalyzeNews(ctx context.Context, newsID uint) error {
	db := config.GetDB()
	var news model.News
	if err := db.First(&news, newsID).Error; err != nil {
		return err
	}

	// 1. Prepare Prompt
	prompt := fmt.Sprintf(`You are a professional news analyst. Please analyze the following news content and output a JSON object with the following fields:
- summary: A concise summary of the news (50-100 words).
- sentiment: One of "Positive", "Negative", or "Neutral".
- keywords: A list of 3-5 key entities or topics.
- category: A single category (e.g., Technology, Finance, Politics, Sports, Entertainment).

News Content:
%s`, news.Content)

	// 2. Call LLM (Mock or Real)
	var analysisResult model.NewsAnalysis
	
	if s.apiKey == "" {
		log.Println("OPENAI_API_KEY not found, using mock analysis.")
		analysisResult = s.mockAnalysis(news.Content)
	} else {
		var err error
		analysisResult, err = s.callLLM(ctx, prompt)
		if err != nil {
			log.Printf("LLM call failed: %v", err)
			return err
		}
	}

	// 3. Save Result
	analysisResult.NewsID = news.ID
	
	// Check if analysis already exists
	var existing model.NewsAnalysis
	if err := db.Where("news_id = ?", news.ID).First(&existing).Error; err == nil {
		analysisResult.ID = existing.ID
		analysisResult.CreatedAt = existing.CreatedAt
		analysisResult.DeletedAt = existing.DeletedAt
		if err := db.Save(&analysisResult).Error; err != nil {
			return err
		}
	} else {
		if err := db.Create(&analysisResult).Error; err != nil {
			return err
		}
	}

	log.Printf("Analysis completed for news %d", news.ID)
	return nil
}

func (s *AnalysisService) mockAnalysis(content string) model.NewsAnalysis {
	// Simple mock logic
	summary := "This is a mock summary generated because no API key was provided. The system is functioning correctly but running in simulation mode."
	if len(content) > 100 {
		summary = content[:100] + "..."
	}
	
	return model.NewsAnalysis{
		Summary:   summary,
		Sentiment: "Neutral",
		Keywords:  `["Mock", "Test", "System"]`,
		Category:  "General",
	}
}

type chatCompletionRequest struct {
	Model    string    `json:"model"`
	Messages []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func (s *AnalysisService) callLLM(ctx context.Context, prompt string) (model.NewsAnalysis, error) {
	reqBody := chatCompletionRequest{
		Model: "gpt-3.5-turbo", // Or user configured model
		Messages: []message{
			{Role: "user", Content: prompt},
		},
	}
	
	jsonBody, _ := json.Marshal(reqBody)
	
	req, err := http.NewRequestWithContext(ctx, "POST", s.baseURL+"/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		return model.NewsAnalysis{}, err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return model.NewsAnalysis{}, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != 200 {
		return model.NewsAnalysis{}, fmt.Errorf("API returned status: %d", resp.StatusCode)
	}
	
	var apiResp chatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return model.NewsAnalysis{}, err
	}
	
	if len(apiResp.Choices) == 0 {
		return model.NewsAnalysis{}, fmt.Errorf("no choices in response")
	}
	
	content := apiResp.Choices[0].Message.Content
	
	// Parse JSON from content (it might be wrapped in markdown code blocks)
	content = cleanJSON(content)
	
	var result struct {
		Summary   string   `json:"summary"`
		Sentiment string   `json:"sentiment"`
		Keywords  []string `json:"keywords"`
		Category  string   `json:"category"`
	}
	
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return model.NewsAnalysis{}, fmt.Errorf("failed to parse JSON from LLM: %v. Content: %s", err, content)
	}
	
	keywordsJSON, _ := json.Marshal(result.Keywords)
	
	return model.NewsAnalysis{
		Summary:   result.Summary,
		Sentiment: result.Sentiment,
		Keywords:  string(keywordsJSON),
		Category:  result.Category,
	}, nil
}

func cleanJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```json") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimSuffix(s, "```")
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
	}
	return strings.TrimSpace(s)
}
