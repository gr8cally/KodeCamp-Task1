package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

var banned = []string{
	"kill", "bomb", "hack",
}
var bannedRe = regexp.MustCompile(`(?i)\b(` + strings.Join(banned, `|`) + `)\b`)

type part struct {
	Text string `json:"text,omitempty"`
}

type content struct {
	Role  string `json:"role,omitempty"`
	Parts []part `json:"parts,omitempty"`
}

type genReq struct {
	SystemInstruction *content  `json:"systemInstruction,omitempty"`
	Contents          []content `json:"contents"`
}

type candidate struct {
	Content content `json:"content"`
}

type genResp struct {
	Candidates []candidate `json:"candidates"`
}

func violatesPolicy(s string) (bool, string) {
	loc := bannedRe.FindStringIndex(s)
	if loc == nil {
		return false, ""
	}
	return true, s[loc[0]:loc[1]]
}

func redactAll(s string) (string, int) {
	matches := bannedRe.FindAllString(s, -1)
	if len(matches) == 0 {
		return s, 0
	}
	redacted := bannedRe.ReplaceAllString(s, "[REDACTED]")
	return redacted, len(matches)
}

func callGemini(apiKey, model, systemPrompt, userPrompt string) (string, error) {
	if apiKey == "" {
		return "", errors.New("missing GEMINI_API_KEY")
	}

	body := genReq{
		SystemInstruction: &content{
			Parts: []part{{Text: systemPrompt}},
		},
		Contents: []content{
			{
				Role:  "user",
				Parts: []part{{Text: userPrompt}},
			},
		},
	}

	j, _ := json.Marshal(body)
	url := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s",
		model, apiKey,
	)

	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(j))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 30 * time.Second}

	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode/100 != 2 {
		b, _ := io.ReadAll(res.Body)
		return "", fmt.Errorf("gemini error: status=%d body=%s", res.StatusCode, string(b))
	}

	var gr genResp
	if err := json.NewDecoder(res.Body).Decode(&gr); err != nil {
		return "", err
	}
	if len(gr.Candidates) == 0 || len(gr.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("no candidates returned")
	}

	var sb strings.Builder
	for _, p := range gr.Candidates[0].Content.Parts {
		sb.WriteString(p.Text)
	}
	return sb.String(), nil
}

func main() {
	prompt := flag.String("prompt", "", "user prompt (if blank, error)")
	apiKey := flag.String("key", "", "Gemini api key")
	flag.Parse()

	model := "gemini-2.5-flash"
	sysPrompt := "You are a concise, helpful assistant. Refuse harmful requests."

	fmt.Println("starting The Program")
	userPrompt := *prompt
	if userPrompt == "" {
		fmt.Println("Error: did not pass in the -prompt flag, example: -prompt \"How to be a developer\" ")
		return
	}

	// 1) Input moderation
	if bad, word := violatesPolicy(userPrompt); bad {
		fmt.Println("Your input/output violated the moderation policy.")
		fmt.Printf("(Blocked word in input: %q)\n", word)
		return
	}

	fmt.Println("Loading...")

	// 2) Call AI
	// apiKey = "AIzaSyC1NnTa8cFi3smBdBMctH2mcP15SpJYKPs"
	out, err := callGemini(*apiKey, model, sysPrompt, userPrompt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "API error: %v\n", err)
		os.Exit(1)
	}

	// 3) Output moderation (redact)
	redacted, n := redactAll(out)
	if n > 0 {
		fmt.Println("[NOTE] Output contained disallowed words and was redacted.")
	}
	fmt.Println(redacted)
}
