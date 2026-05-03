package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Rss struct {
	Channel Channel `xml:"channel"`
}

type Channel struct {
	Items []Item `xml:"item"`
}

type Item struct {
	Title       string `xml:"title"`
	Description string `xml:"description"`
}

type GeminiRequest struct {
	Contents []Content `json:"contents"`
}

type Content struct {
	Parts []Part `json:"parts"`
}

type Part struct {
	Text string `json:"text"`
}

type GeminiResponse struct {
	Candidates []Candidate `json:"candidates"`
}

type Candidate struct {
	Content Content `json:"content"`
}

type AnalysisResult struct {
	Ticker    string `json:"ticker"`
	Sentiment string `json:"sentiment"`
	Reasoning string `json:"reasoning"`
}

var latestResults []AnalysisResult = make([]AnalysisResult, 0)

func main() {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found or error loading it, relying on environment variables")
	}

	http.HandleFunc("/api/run-agent", handleRunAgent)

	port := "8080"
	fmt.Printf("Market Synthesizer backend listening on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleRunAgent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	feedURL := "https://news.google.com/rss/search?q=Indian+Stock+Market+when:1d&hl=en-IN&gl=IN&ceid=IN:en"
	resp, err := http.Get(feedURL)
	if err != nil || resp.StatusCode != 200 {
		http.Error(w, "Failed to fetch RSS feed", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	var rss Rss
	if err := xml.Unmarshal(bodyBytes, &rss); err != nil {
		http.Error(w, "Failed to parse RSS feed", http.StatusInternalServerError)
		return
	}

	var newsSummaries string
	count := 0
	for _, item := range rss.Channel.Items {
		newsSummaries += fmt.Sprintf("- %s: %s\n", item.Title, item.Description)
		count++
		if count >= 10 {
			break
		}
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		apiKey = "YOUR_GEMINI_API_KEY" // PLACEHOLDER
	}

	prompt := "You are a financial analyst. Read these news summaries. Identify the top 3 most impactful stories for specific public companies in the Indian stock market. For each, predict the stock's price movement for the coming week based on this news. Output a JSON array of objects containing: ticker (the stock symbol, e.g. RELIANCE.NS), sentiment (Bullish, Bearish, or Neutral), and reasoning (one strictly factual sentence explaining why you predict this movement for the coming week). "

	symbols := r.URL.Query().Get("symbols")
	if symbols != "" {
		prompt += fmt.Sprintf("Additionally, you MUST include a coming-week prediction for the following specific stock symbols: %s. If the provided news summaries do not mention a symbol, output a Neutral sentiment and state that no recent news was found in the reasoning. ", symbols)
	}

	prompt += "Output ONLY valid JSON array without markdown wrapping.\n\n" + newsSummaries

	geminiReq := GeminiRequest{
		Contents: []Content{
			{Parts: []Part{{Text: prompt}}},
		},
	}

	reqBody, _ := json.Marshal(geminiReq)
	geminiURL := "https://generativelanguage.googleapis.com/v1beta/models/gemini-3.1-flash-lite-preview:generateContent?key=" + apiKey

	geminiResp, err := http.Post(geminiURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		http.Error(w, "Failed to call Gemini API", http.StatusInternalServerError)
		return
	}
	defer geminiResp.Body.Close()

	if geminiResp.StatusCode != 200 {
		errBytes, _ := io.ReadAll(geminiResp.Body)
		log.Printf("Gemini API error: %s\n", string(errBytes))
		http.Error(w, "Gemini API returned error status", http.StatusInternalServerError)
		return
	}

	var gResp GeminiResponse
	if err := json.NewDecoder(geminiResp.Body).Decode(&gResp); err != nil {
		http.Error(w, "Failed to parse Gemini response", http.StatusInternalServerError)
		return
	}

	if len(gResp.Candidates) > 0 && len(gResp.Candidates[0].Content.Parts) > 0 {
		jsonText := gResp.Candidates[0].Content.Parts[0].Text
		jsonText = cleanJSONResponse(jsonText)

		var results []AnalysisResult
		err = json.Unmarshal([]byte(jsonText), &results)
		if err == nil {
			latestResults = results
		} else {
			log.Printf("Error unmarshaling JSON from Gemini: %v\nRaw text: %s\n", err, jsonText)
		}
	}

	json.NewEncoder(w).Encode(latestResults)
}

func cleanJSONResponse(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```json") {
		s = strings.TrimPrefix(s, "```json")
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
	}
	if strings.HasSuffix(s, "```") {
		s = strings.TrimSuffix(s, "```")
	}
	return strings.TrimSpace(s)
}
