package extract

import (
	"context"
	"testing"
)

func TestOpenAIEffort(t *testing.T) {
	for _, effort := range []string{"", "medium", "high", "none"} {
		t.Run(effort, func(t *testing.T) {
			f := newFakeJSON(t, ok, openAIReply("stop", `{"date":null,"total":null,"merchant":null,"uncertain":[]}`, ""))
			reader := NewOpenAI("", "model", f.srv.URL)
			want := "low"
			if effort != "" {
				reader.Effort, want = effort, effort
			}
			if _, err := reader.Extract(context.Background(), "image/png", []byte("png"), false); err != nil {
				t.Fatal(err)
			}
			got, present := f.body["reasoning_effort"]
			if effort == "none" {
				if present {
					t.Fatalf("unsupported effort field sent: %v", got)
				}
				return
			}
			if got != want {
				t.Fatalf("effort=%v, want %s", got, want)
			}
		})
	}
}
