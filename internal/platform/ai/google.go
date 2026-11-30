package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const googleTranslateURL = "https://translation.googleapis.com/language/translate/v2"

// ErrUnavailable marks failures of the external translation service.
var ErrUnavailable = errors.New("translation service unavailable")

var htmlTag = regexp.MustCompile(`<[a-zA-Z][^>]*>`)

// Google translates text with the Google Cloud Translation API (v2, basic).
type Google struct {
	apiKey   string
	endpoint string
	client   *http.Client
}

func NewGoogle(apiKey string) *Google {
	return &Google{apiKey: apiKey, endpoint: googleTranslateURL, client: &http.Client{Timeout: 30 * time.Second}}
}

// NewTranslator returns the Google translator when an API key is configured and the stub otherwise.
func NewTranslator(googleAPIKey string) Translator {
	if googleAPIKey != "" {
		return NewGoogle(googleAPIKey)
	}
	return Stub{}
}

func (g *Google) Translate(ctx context.Context, req TranslateRequest) (TranslateResult, error) {
	if strings.TrimSpace(req.Text) == "" || req.SourceLanguage == req.TargetLanguage {
		return TranslateResult{Text: req.Text}, nil
	}
	format := "text"
	if htmlTag.MatchString(req.Text) {
		format = "html"
	}
	payload := map[string]string{"q": req.Text, "target": req.TargetLanguage, "format": format}
	if req.SourceLanguage != "" {
		payload["source"] = req.SourceLanguage
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return TranslateResult{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, g.endpoint, bytes.NewReader(body))
	if err != nil {
		return TranslateResult{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Goog-Api-Key", g.apiKey)
	response, err := g.client.Do(request)
	if err != nil {
		return TranslateResult{}, fmt.Errorf("%w: %s", ErrUnavailable, redact(err.Error(), g.apiKey))
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return TranslateResult{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	var parsed struct {
		Data struct {
			Translations []struct {
				TranslatedText string `json:"translatedText"`
			} `json:"translations"`
		} `json:"data"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(data, &parsed)
	if response.StatusCode != http.StatusOK {
		return TranslateResult{}, fmt.Errorf("%w: google returned %d: %s", ErrUnavailable, response.StatusCode, redact(parsed.Error.Message, g.apiKey))
	}
	if len(parsed.Data.Translations) == 0 {
		return TranslateResult{}, fmt.Errorf("%w: empty response", ErrUnavailable)
	}
	text := parsed.Data.Translations[0].TranslatedText
	if format == "text" {
		text = html.UnescapeString(text)
	}
	return TranslateResult{Text: text}, nil
}

func redact(message, secret string) string {
	if secret == "" {
		return message
	}
	return strings.ReplaceAll(message, secret, "***")
}
