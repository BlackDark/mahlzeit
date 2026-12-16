// Package extract reads date, total and merchant from receipt files with an
// LLM: Claude, Gemini or any OpenAI-compatible API. Results are suggestions;
// the employee checks every receipt.
package extract

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/blackdark/mahlzeit/internal/app"
	"github.com/blackdark/mahlzeit/internal/money"
)

const prompt = `This is a German shop or restaurant receipt (Kassenbon) photographed or scanned by its owner.
Read the purchase date, the total amount paid (Gesamtbetrag / Summe / zu zahlen, in EUR, including VAT) and the merchant's name.
Use null for a value you cannot read. List in "uncertain" every field you had to guess (blurry, cut off, several candidates).`

const mealPricePrompt = `

Also read the price of the meal ("mealPrice", in EUR, including VAT): what the buyer eats and drinks as one meal on that day, or during that day's work break. The receipt may contain other items.
- Count food and drinks that are ready to eat or used for that one meal, including sandwich ingredients, fruit, a dessert and a drink.
- Leave out everything that is not food or drink (household goods, cosmetics, magazines, bags), tobacco, gift cards, deposit (Pfand, also returned deposit), and food clearly bought as a stock for other days.
- Subtract discounts from the items they belong to.
- List every item you left out in "excludedItems" with its name and price as printed, e.g. "Spülmittel 2,49".
- If every item belongs to the meal, "mealPrice" equals the total and "excludedItems" is empty.
- If single items are not readable, "mealPrice" is null. If you had to guess which items belong to the meal, or there are meals for several people, add "mealPrice" to "uncertain".`

func promptFor(mealPrice bool) string {
	if mealPrice {
		return prompt + mealPricePrompt
	}
	return prompt
}

func schemaFor(mealPrice bool) map[string]any {
	fields := []string{"date", "total", "merchant"}
	properties := map[string]any{
		"date":     map[string]any{"type": []string{"string", "null"}, "description": "purchase date as YYYY-MM-DD"},
		"total":    map[string]any{"type": []string{"number", "null"}, "description": "total in EUR, e.g. 7.89"},
		"merchant": map[string]any{"type": []string{"string", "null"}, "description": "shop name, e.g. REWE"},
	}
	required := []string{"date", "total", "merchant", "uncertain"}
	if mealPrice {
		fields = append(fields, "mealPrice")
		properties["excludedItems"] = map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "items not part of the meal, name and price"}
		properties["mealPrice"] = map[string]any{"type": []string{"number", "null"}, "description": "price of the meal in EUR, at most the total"}
		required = append(required, "excludedItems", "mealPrice")
	}
	properties["uncertain"] = map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": fields}}
	return map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}
}

type answer struct {
	Date          *string  `json:"date"`
	Total         *float64 `json:"total"`
	Merchant      *string  `json:"merchant"`
	MealPrice     *float64 `json:"mealPrice"`
	ExcludedItems []string `json:"excludedItems"`
	Uncertain     []string `json:"uncertain"`
}

const (
	maxExcludedItems = 50
	maxItemRunes     = 100
	maxMerchantRunes = 200
)

// convert validates the answer; implausible values are dropped and marked
// uncertain instead of being saved.
func convert(a answer) app.Extraction {
	ex := app.Extraction{Uncertain: a.Uncertain}
	if a.Date != nil {
		if _, err := time.Parse(time.DateOnly, *a.Date); err == nil {
			ex.Date = *a.Date
		} else {
			ex.Uncertain = append(ex.Uncertain, "date")
		}
	}
	if a.Total != nil && *a.Total > 0 && *a.Total < 1000 {
		ex.Total = money.Cents(math.Round(*a.Total * 100))
	} else if a.Total != nil {
		ex.Uncertain = append(ex.Uncertain, "total")
	}
	if a.MealPrice != nil {
		if price := money.Cents(math.Round(*a.MealPrice * 100)); price > 0 && price <= ex.Total {
			ex.MealPrice = price
			ex.ExcludedItems = excludedItems(a.ExcludedItems)
		} else {
			ex.Uncertain = append(ex.Uncertain, "mealPrice")
		}
	}
	if a.Merchant != nil {
		ex.Merchant = truncate(strings.TrimSpace(*a.Merchant), maxMerchantRunes)
	}
	return ex
}

func truncate(s string, maxRunes int) string {
	r := []rune(s)
	return string(r[:min(len(r), maxRunes)])
}

func excludedItems(items []string) []string {
	var out []string
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		out = append(out, truncate(item, maxItemRunes))
		if len(out) == maxExcludedItems {
			break
		}
	}
	return out
}

// parseAnswer reads the model's JSON. Models without structured output may
// wrap it in a Markdown code fence.
func parseAnswer(text string) (app.Extraction, error) {
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(strings.TrimSpace(text), "```")
	var a answer
	if err := json.Unmarshal([]byte(text), &a); err != nil {
		return app.Extraction{}, fmt.Errorf("unexpected answer: %w", err)
	}
	return convert(a), nil
}

// errDeclined marks a request the model refused to answer.
var errDeclined = errors.New("the model declined the request")

// retryWaits are the pauses before retrying a rate-limited or failed request.
var retryWaits = []time.Duration{2 * time.Second, 5 * time.Second, 15 * time.Second}

// postJSON sends body to url and decodes the JSON response into out. Rate
// limits (429) and server errors (5xx) are retried; error messages carry the
// status only, never the response body, which may echo receipt content.
func postJSON(ctx context.Context, client *http.Client, url string, header http.Header, body, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
		if err != nil {
			return err
		}
		req.Header = header.Clone()
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		retry := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		if retry && attempt < len(retryWaits) {
			resp.Body.Close()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(retryWaits[attempt]):
			}
			continue
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			_, _ = io.Copy(io.Discard, resp.Body)
			return fmt.Errorf("api: status %d", resp.StatusCode)
		}
		return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
	}
}
