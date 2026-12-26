package main

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/blackdark/mahlzeit/internal/folderimport"
)

func TestExtractConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    ExtractConfig
		wantErr string
	}{
		{"claude without key is off", nil, ExtractConfig{Provider: "claude", Fallback: true}, ""},
		{"claude", map[string]string{"ANTHROPIC_API_KEY": "a"}, ExtractConfig{Provider: "claude", Enabled: true, APIKey: "a", Fallback: true}, ""},
		{"gemini", map[string]string{"MAHLZEIT_EXTRACT_PROVIDER": "gemini", "GEMINI_API_KEY": "g"}, ExtractConfig{Provider: "gemini", Enabled: true, APIKey: "g", Fallback: true}, ""},
		{"gemini needs a key", map[string]string{"MAHLZEIT_EXTRACT_PROVIDER": "gemini"}, ExtractConfig{}, "GEMINI_API_KEY is required"},
		{"openrouter", map[string]string{"MAHLZEIT_EXTRACT_PROVIDER": "openai", "OPENAI_API_KEY": "o", "MAHLZEIT_EXTRACT_MODEL": "google/gemini-flash", "MAHLZEIT_EXTRACT_BASE_URL": "https://openrouter.ai/api/v1"},
			ExtractConfig{Provider: "openai", Enabled: true, Effort: "low", APIKey: "o", Model: "google/gemini-flash", BaseURL: "https://openrouter.ai/api/v1", Fallback: true}, ""},
		{"ollama without key", map[string]string{"MAHLZEIT_EXTRACT_PROVIDER": "openai", "MAHLZEIT_EXTRACT_MODEL": "qwen2.5vl", "MAHLZEIT_EXTRACT_BASE_URL": "http://ollama:11434/v1"},
			ExtractConfig{Provider: "openai", Enabled: true, Effort: "low", Model: "qwen2.5vl", BaseURL: "http://ollama:11434/v1", Fallback: true}, ""},
		{"openai needs a model", map[string]string{"MAHLZEIT_EXTRACT_PROVIDER": "openai"}, ExtractConfig{}, "MAHLZEIT_EXTRACT_MODEL is required"},
		{"unknown provider", map[string]string{"MAHLZEIT_EXTRACT_PROVIDER": "mistral"}, ExtractConfig{}, "must be claude, gemini or openai"},
		{"bad base URL", map[string]string{"MAHLZEIT_EXTRACT_PROVIDER": "openai", "MAHLZEIT_EXTRACT_MODEL": "m", "MAHLZEIT_EXTRACT_BASE_URL": "openrouter.ai"}, ExtractConfig{}, "MAHLZEIT_EXTRACT_BASE_URL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, k := range []string{"MAHLZEIT_EXTRACT_EFFORT", "MAHLZEIT_EXTRACT_PROVIDER", "MAHLZEIT_EXTRACT_MODEL", "MAHLZEIT_EXTRACT_BASE_URL", "MAHLZEIT_EXTRACT_FALLBACK", "ANTHROPIC_API_KEY", "ANTHROPIC_API_KEY_FILE", "GEMINI_API_KEY", "GEMINI_API_KEY_FILE", "OPENAI_API_KEY", "OPENAI_API_KEY_FILE"} {
				t.Setenv(k, "") // restores the variable after the test
				os.Unsetenv(k)
			}
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			got, err := extractConfig()
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("got %+v, %v\nwant %+v", got, err, tt.want)
			}
		})
	}
}

func TestFolderConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
		check   func(*folderimport.Config) bool
	}{
		{"off without URL", nil, "", func(f *folderimport.Config) bool { return f == nil }},
		{"nextcloud", map[string]string{"MAHLZEIT_WEBDAV_URL": "https://cloud.example.com/remote.php/dav/files/max/Belege/", "MAHLZEIT_WEBDAV_USERNAME": "max", "MAHLZEIT_WEBDAV_PASSWORD": "app-pw"}, "",
			func(f *folderimport.Config) bool {
				return f.URL == "https://cloud.example.com/remote.php/dav/files/max/Belege" && f.Password == "app-pw" && f.ProcessedFolder == "Verarbeitet" && f.FailedFolder == "Fehlgeschlagen" && f.Interval == 5*time.Minute && f.MaxBytes == 1<<20
			}},
		{"credentials in URL", map[string]string{"MAHLZEIT_WEBDAV_URL": "https://max:pw@cloud.example.com/dav"}, "without credentials", nil},
		{"interval too short", map[string]string{"MAHLZEIT_WEBDAV_URL": "https://cloud.example.com/dav", "MAHLZEIT_WEBDAV_INTERVAL": "10s"}, "at least 1m", nil},
		{"processed folder escapes", map[string]string{"MAHLZEIT_WEBDAV_URL": "https://cloud.example.com/dav", "MAHLZEIT_WEBDAV_PROCESSED_FOLDER": "../x"}, "subfolder", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, k := range []string{"MAHLZEIT_WEBDAV_URL", "MAHLZEIT_WEBDAV_USERNAME", "MAHLZEIT_WEBDAV_PASSWORD", "MAHLZEIT_WEBDAV_PASSWORD_FILE", "MAHLZEIT_WEBDAV_PROCESSED_FOLDER", "MAHLZEIT_WEBDAV_DELETE", "MAHLZEIT_WEBDAV_INTERVAL"} {
				t.Setenv(k, "") // restores the variable after the test
				os.Unsetenv(k)
			}
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			got, err := folderConfig(1 << 20)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || !tt.check(got) {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestTimeZoneConfig(t *testing.T) {
	for _, tt := range []struct{ value, want string }{
		{"", "Europe/Berlin"},
		{" ", "Europe/Berlin"},
		{"America/New_York", "America/New_York"},
		{"UTC", "UTC"},
	} {
		t.Setenv("MAHLZEIT_TIME_ZONE", tt.value)
		if c, err := LoadConfig(); err != nil || c.TimeZone.String() != tt.want {
			t.Errorf("%q: got %v, %v, want %s", tt.value, c.TimeZone, err, tt.want)
		}
	}
	for _, value := range []string{"Berlin", "Local"} {
		t.Setenv("MAHLZEIT_TIME_ZONE", value)
		if _, err := LoadConfig(); err == nil || !strings.Contains(err.Error(), "MAHLZEIT_TIME_ZONE") {
			t.Errorf("%q is accepted: %v", value, err)
		}
	}
}
