package extract

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/blackdark/mahlzeit/internal/app"
)

const mixedReceipt = `{"date":"2026-10-05","total":12.40,"merchant":"REWE","excludedItems":["Spülmittel 2,49"],"mealPrice":8.5,"uncertain":["mealPrice"]}`

func TestMealPriceIsRequestedOnlyWhenOn(t *testing.T) {
	claude, claudeBody, _ := fakeAPI(t, "end_turn", mixedReceipt)
	gemini := newFakeJSON(t, ok, geminiReply("STOP", mixedReceipt))
	openAI := newFakeJSON(t, ok, openAIReply("stop", mixedReceipt, ""))
	for name, tt := range map[string]struct {
		reader app.Extractor
		body   *map[string]any
	}{
		"claude": {NewClaude("key", "", false, option.WithBaseURL(claude.URL), option.WithMaxRetries(0)), claudeBody},
		"gemini": {NewGemini("key", "", gemini.srv.URL), &gemini.body},
		"openai": {NewOpenAI("key", "model", openAI.srv.URL), &openAI.body},
	} {
		t.Run(name, func(t *testing.T) {
			ex, err := tt.reader.Extract(context.Background(), "image/png", []byte("png"), true)
			if err != nil {
				t.Fatal(err)
			}
			if ex.Total != 1240 || ex.MealPrice != 850 || !slices.Equal(ex.ExcludedItems, []string{"Spülmittel 2,49"}) || !slices.Contains(ex.Uncertain, "mealPrice") {
				t.Fatalf("extraction = %+v", ex)
			}
			if sent, _ := json.Marshal(*tt.body); !strings.Contains(string(sent), "excludedItems") {
				t.Fatalf("meal price not requested: %s", sent)
			}
			if _, err := tt.reader.Extract(context.Background(), "image/png", []byte("png"), false); err != nil {
				t.Fatal(err)
			}
			if sent, _ := json.Marshal(*tt.body); strings.Contains(string(sent), "mealPrice") {
				t.Fatalf("meal price requested while off: %s", sent)
			}
		})
	}
}

func TestImplausibleMealPriceIsDropped(t *testing.T) {
	for name, a := range map[string]answer{
		"above total":   {Total: new(8.0), MealPrice: new(8.01)},
		"zero":          {Total: new(8.0), MealPrice: new(0.0)},
		"total missing": {MealPrice: new(5.0)},
	} {
		if ex := convert(a); ex.MealPrice != 0 || !slices.Contains(ex.Uncertain, "mealPrice") {
			t.Errorf("%s: %+v", name, ex)
		}
	}
	if ex := convert(answer{Total: new(8.0), MealPrice: new(8.0)}); ex.MealPrice != 800 || len(ex.Uncertain) != 0 {
		t.Errorf("whole receipt: %+v", ex)
	}
}
