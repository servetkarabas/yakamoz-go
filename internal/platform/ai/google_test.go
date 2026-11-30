package ai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fakeGoogle(t *testing.T, handler func(map[string]string) (int, string)) (*Google, *[]map[string]string) {
	t.Helper()
	var requests []map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Goog-Api-Key") != "secret-key" || r.URL.RawQuery != "" {
			t.Errorf("api key must be sent in the header only, got header %q query %q", r.Header.Get("X-Goog-Api-Key"), r.URL.RawQuery)
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		requests = append(requests, body)
		status, response := handler(body)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)
	g := NewGoogle("secret-key")
	g.endpoint = server.URL
	return g, &requests
}

func TestGoogleTranslatesPlainTextAndUnescapesEntities(t *testing.T) {
	g, requests := fakeGoogle(t, func(map[string]string) (int, string) {
		return 200, `{"data":{"translations":[{"translatedText":"It&#39;s a &quot;sea&quot;"}]}}`
	})
	result, err := g.Translate(context.Background(), TranslateRequest{Text: "deniz", SourceLanguage: "tr", TargetLanguage: "en"})
	if err != nil || result.Text != `It's a "sea"` {
		t.Fatalf("result = %q, %v", result.Text, err)
	}
	got := (*requests)[0]
	if got["q"] != "deniz" || got["source"] != "tr" || got["target"] != "en" || got["format"] != "text" {
		t.Fatalf("request = %#v", got)
	}
}

func TestGoogleUsesHTMLFormatForRichText(t *testing.T) {
	g, requests := fakeGoogle(t, func(map[string]string) (int, string) {
		return 200, `{"data":{"translations":[{"translatedText":"<p>Hello <a href=\"https://x.test\">world</a></p>"}]}}`
	})
	result, err := g.Translate(context.Background(), TranslateRequest{Text: `<p>Merhaba <a href="https://x.test">dünya</a></p>`, SourceLanguage: "tr", TargetLanguage: "en"})
	if err != nil || result.Text != `<p>Hello <a href="https://x.test">world</a></p>` {
		t.Fatalf("result = %q, %v", result.Text, err)
	}
	if (*requests)[0]["format"] != "html" {
		t.Fatalf("format = %q", (*requests)[0]["format"])
	}
}

func TestGoogleSkipsEmptyAndSameLanguage(t *testing.T) {
	g, requests := fakeGoogle(t, func(map[string]string) (int, string) { return 500, "" })
	for _, req := range []TranslateRequest{{Text: "  ", TargetLanguage: "en"}, {Text: "x", SourceLanguage: "en", TargetLanguage: "en"}} {
		if result, err := g.Translate(context.Background(), req); err != nil || result.Text != req.Text {
			t.Fatalf("result = %q, %v", result.Text, err)
		}
	}
	if len(*requests) != 0 {
		t.Fatalf("made %d requests", len(*requests))
	}
}

func TestGoogleReportsUnavailableWithoutLeakingKey(t *testing.T) {
	g, _ := fakeGoogle(t, func(map[string]string) (int, string) {
		return 403, `{"error":{"message":"API key secret-key is not valid"}}`
	})
	_, err := g.Translate(context.Background(), TranslateRequest{Text: "x", SourceLanguage: "tr", TargetLanguage: "en"})
	if !errors.Is(err, ErrUnavailable) || strings.Contains(err.Error(), "secret-key") || !strings.Contains(err.Error(), "403") {
		t.Fatalf("err = %v", err)
	}
	g.endpoint = "http://127.0.0.1:1"
	if _, err := g.Translate(context.Background(), TranslateRequest{Text: "x", SourceLanguage: "tr", TargetLanguage: "en"}); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("connection error = %v", err)
	}
}

func TestNewTranslatorSelectsProvider(t *testing.T) {
	if _, ok := NewTranslator("").(Stub); !ok {
		t.Error("empty key should use the stub")
	}
	if _, ok := NewTranslator("k").(*Google); !ok {
		t.Error("a key should use google")
	}
}
