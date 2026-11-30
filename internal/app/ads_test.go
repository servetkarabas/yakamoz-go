package app

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/karabas/yakamoz/internal/config"
)

const tinyPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="

func submitAd(t *testing.T, base, email, phone, link string, logo []byte) *http.Response {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("contact_email", email)
	_ = writer.WriteField("contact_phone", phone)
	_ = writer.WriteField("link_url", link)
	part, _ := writer.CreateFormFile("logo", "logo.png")
	_, _ = part.Write(logo)
	_ = writer.Close()
	response, err := http.Post(base+"/api/v1/ads/requests", writer.FormDataContentType(), &body)
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func TestAdRequestLifecycle(t *testing.T) {
	cfg := config.Config{DefaultLanguage: "tr", AITimeout: 2 * time.Second}
	server := httptest.NewServer(NewMemory(cfg, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer server.Close()
	png, _ := base64.StdEncoding.DecodeString(tinyPNG)

	for name, response := range map[string]*http.Response{
		"bad email": submitAd(t, server.URL, "nope", "+44 20 7946 0958", "https://example.com", png),
		"bad phone": submitAd(t, server.URL, "a@b.co", "abc", "https://example.com", png),
		"no phone":  submitAd(t, server.URL, "a@b.co", "", "https://example.com", png),
		"bad link":  submitAd(t, server.URL, "a@b.co", "+44 20 7946 0958", "javascript:alert(1)", png),
		"not image": submitAd(t, server.URL, "a@b.co", "+44 20 7946 0958", "https://example.com", []byte("<html>hi</html>")),
	} {
		if response.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", name, response.StatusCode)
		}
		response.Body.Close()
	}

	response := submitAd(t, server.URL, "a@b.co", "+44 20 7946 0958", "https://example.com", png)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("submit status = %d", response.StatusCode)
	}
	var created struct {
		ID, Status string
		LogoURL    string `json:"logo_url"`
	}
	_ = json.NewDecoder(response.Body).Decode(&created)
	response.Body.Close()
	if created.Status != "pending" {
		t.Fatalf("status = %q", created.Status)
	}

	count := func(path string) int {
		response, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		var values []map[string]any
		_ = json.NewDecoder(response.Body).Decode(&values)
		return len(values)
	}
	if n := count("/api/v1/ads/active"); n != 0 {
		t.Fatalf("active before approval = %d", n)
	}
	if n := count("/api/v1/ads/requests?status=pending"); n != 1 {
		t.Fatalf("pending = %d", n)
	}

	response, _ = http.Post(server.URL+"/api/v1/ads/requests/"+created.ID+"/approve", "application/json", nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("approve status = %d", response.StatusCode)
	}
	response.Body.Close()
	if n := count("/api/v1/ads/active"); n != 1 {
		t.Fatalf("active after approval = %d", n)
	}

	response, _ = http.Get(server.URL + created.LogoURL)
	got, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.Header.Get("Content-Type") != "image/png" || !bytes.Equal(got, png) {
		t.Fatalf("logo content-type=%q len=%d", response.Header.Get("Content-Type"), len(got))
	}

	response, _ = http.Post(server.URL+"/api/v1/ads/requests/"+created.ID+"/reject", "application/json", nil)
	response.Body.Close()
	if n := count("/api/v1/ads/active"); n != 0 {
		t.Fatalf("active after reject = %d", n)
	}

	response = submitAd(t, server.URL, "a@b.co", "+44 20 7946 0958", "https://example.com", nil)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("submit without logo status = %d", response.StatusCode)
	}
	var noLogo struct {
		ID      string
		LogoURL string `json:"logo_url"`
	}
	_ = json.NewDecoder(response.Body).Decode(&noLogo)
	response.Body.Close()
	if noLogo.LogoURL != "" {
		t.Fatalf("logo_url without logo = %q", noLogo.LogoURL)
	}
	response, _ = http.Get(server.URL + "/api/v1/ads/requests/" + noLogo.ID + "/logo")
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("logo status without logo = %d", response.StatusCode)
	}
}
