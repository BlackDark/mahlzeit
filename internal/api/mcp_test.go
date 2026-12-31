package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

// agent connects an MCP client with the given token.
func (s *testServer) agent(t *testing.T, token string) (*mcp.ClientSession, error) {
	t.Helper()
	c := mcp.NewClient(&mcp.Implementation{Name: "test-agent", Version: "1"}, nil)
	transport := &mcp.StreamableClientTransport{Endpoint: s.URL + "/mcp", HTTPClient: &http.Client{Transport: bearer(token)}}
	sess, err := c.Connect(context.Background(), transport, nil)
	if err == nil {
		t.Cleanup(func() { sess.Close() })
	}
	return sess, err
}

// call runs a tool and returns its text, failing the test on a protocol error.
func call(t *testing.T, sess *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := sess.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if len(res.Content) == 0 {
		t.Fatalf("%s: no content", name)
	}
	if img, ok := res.Content[0].(*mcp.ImageContent); ok {
		return img.MIMEType, res.IsError
	}
	return res.Content[0].(*mcp.TextContent).Text, res.IsError
}

func (c *client) token(name string) string {
	c.t.Helper()
	var tok struct {
		ID    int64  `json:"id"`
		Token string `json:"token"`
	}
	if st := c.do("POST", "/api/me/tokens", map[string]any{"name": name}, &tok); st != 201 {
		c.t.Fatalf("create token: %d", st)
	}
	return tok.Token
}

// TestMCPAgentAccess covers the MCP endpoint: tokens authenticate only
// there, uploads start as pending, unknown IDs are not found, and a revoked
// token stops working at once.
func TestMCPAgentAccess(t *testing.T) {
	s := newServer(t)
	owner := s.client(t)
	owner.setup()

	for _, token := range []string{"", "mahlzeit_wrong"} {
		if _, err := s.agent(t, token); err == nil {
			t.Errorf("token %q connected", token)
		}
	}
	token := owner.token("Claude")
	req, _ := http.NewRequest("GET", s.URL+"/api/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	if resp, err := http.DefaultClient.Do(req); err != nil || resp.StatusCode != 401 {
		t.Fatalf("token on /api: %v %v", resp.StatusCode, err)
	}

	sess, err := s.agent(t, token)
	if err != nil {
		t.Fatal(err)
	}
	tools, err := sess.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
		switch tool.Name {
		case "upload_receipt":
			if tool.Annotations.ReadOnlyHint || tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint {
				t.Errorf("upload_receipt annotations = %+v", tool.Annotations)
			}
		case "update_receipt":
			if tool.Annotations.ReadOnlyHint || tool.Annotations.DestructiveHint == nil || !*tool.Annotations.DestructiveHint || !tool.Annotations.IdempotentHint || tool.Annotations.OpenWorldHint == nil || *tool.Annotations.OpenWorldHint {
				t.Errorf("update_receipt annotations = %+v", tool.Annotations)
			}
		default:
			if !tool.Annotations.ReadOnlyHint {
				t.Errorf("%s: readOnly = %v", tool.Name, tool.Annotations.ReadOnlyHint)
			}
		}
	}
	slices.Sort(names)
	want := []string{"get_month", "get_receipt", "get_receipt_image", "list_months", "list_receipts", "update_receipt", "upload_receipt"}
	if !slices.Equal(names, want) {
		t.Fatalf("tools = %v", names)
	}

	text, isErr := call(t, sess, "upload_receipt", map[string]any{"filename": "lunch.png", "content": base64.StdEncoding.EncodeToString(pngBytes()), "note": "Kantine"})
	var uploaded struct {
		ID     int64  `json:"id"`
		Status string `json:"status"`
	}
	if isErr || json.Unmarshal([]byte(text), &uploaded) != nil || uploaded.Status != "pending" {
		t.Fatalf("upload: %s", text)
	}
	if text, _ := call(t, sess, "list_receipts", map[string]any{"status": "pending"}); !strings.Contains(text, `"filename":"lunch.png"`) {
		t.Errorf("pending: %s", text)
	}
	if text, isErr := call(t, sess, "list_receipts", map[string]any{"status": "void"}); !isErr || !strings.Contains(text, `"code":"validation"`) {
		t.Errorf("bad status: %s", text)
	}
	if mime, isErr := call(t, sess, "get_receipt_image", map[string]any{"id": uploaded.ID}); isErr || mime != "image/png" {
		t.Errorf("image: %s", mime)
	}
	for _, tool := range []string{"get_receipt", "get_receipt_image"} {
		if text, isErr := call(t, sess, tool, map[string]any{"id": uploaded.ID + 100}); !isErr || !strings.Contains(text, `"code":"not_found"`) {
			t.Errorf("%s of an unknown ID: %s", tool, text)
		}
	}
	if text, isErr := call(t, sess, "get_month", map[string]any{"month": "2026-11"}); isErr || !strings.Contains(text, `"month":"2026-11"`) {
		t.Errorf("month: %s", text)
	}
	if text, isErr := call(t, sess, "get_month", map[string]any{"month": "11/2026"}); !isErr || !strings.Contains(text, "month.invalid") {
		t.Errorf("bad month: %s", text)
	}
	if text, isErr := call(t, sess, "list_receipts", map[string]any{"month": "%"}); !isErr || !strings.Contains(text, "month.invalid") {
		t.Errorf("list_receipts with a wildcard month: %s", text)
	}
	if text, isErr := call(t, sess, "upload_receipt", map[string]any{"filename": "x.png", "content": "not base64!"}); !isErr || !strings.Contains(text, "upload.base64") {
		t.Errorf("bad base64: %s", text)
	}
	// The note limit counts characters, not bytes, like the web upload.
	file := base64.StdEncoding.EncodeToString(pngBytes())
	if text, isErr := call(t, sess, "upload_receipt", map[string]any{"filename": "long.png", "content": file, "note": strings.Repeat("ü", 501)}); !isErr || !strings.Contains(text, "upload.note_too_long") {
		t.Errorf("501-character note: %s", text)
	}
	if text, isErr := call(t, sess, "upload_receipt", map[string]any{"filename": "long.png", "content": file, "note": strings.Repeat("ü", 500)}); isErr {
		t.Errorf("500-character note: %s", text)
	}

	var list []struct {
		ID         int64  `json:"id"`
		LastUsedAt string `json:"lastUsedAt"`
	}
	owner.do("GET", "/api/me/tokens", nil, &list)
	if len(list) != 1 || list[0].LastUsedAt == "" {
		t.Fatalf("tokens = %+v", list)
	}
	if st := owner.do("DELETE", fmt.Sprintf("/api/me/tokens/%d", list[0].ID), nil, nil); st != 204 {
		t.Fatalf("delete: %d", st)
	}
	if _, err := s.agent(t, token); err == nil {
		t.Error("revoked token still connects")
	}
}

// TestMCPRejectsBrowserCrossOrigin keeps web pages from driving the
// endpoint with a token they got hold of.
func TestMCPRejectsBrowserCrossOrigin(t *testing.T) {
	s := newServer(t)
	req, _ := http.NewRequest("POST", s.URL+"/mcp", bytes.NewReader([]byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatalf("cross-site POST: %d", resp.StatusCode)
	}
}

// initializeRequest is the first request of a client on the 2025-11-25 revision.
func (s *testServer) initializeRequest(token string) *http.Request {
	req, _ := http.NewRequest("POST", s.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"old","version":"1"}}}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

// TestMCPOlderClientGetsJSON keeps clients on the 2025-11-25 revision
// working, without sessions, and answers with JSON instead of a stream.
func TestMCPOlderClientGetsJSON(t *testing.T) {
	s := newServer(t)
	admin := s.client(t)
	admin.setup()
	req := s.initializeRequest(admin.token("old client"))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		Result struct {
			ProtocolVersion string `json:"protocolVersion"`
			Instructions    string `json:"instructions"`
		} `json:"result"`
	}
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("status %d, content type %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	if resp.Header.Get("Mcp-Session-Id") != "" {
		t.Error("stateless server opened a session")
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || out.Result.ProtocolVersion != "2025-11-25" || out.Result.Instructions == "" {
		t.Fatalf("initialize: %+v, %v", out, err)
	}
}

// TestMCPBehindLocalProxy keeps a reverse proxy on the same host working:
// it connects to the loopback address with the public host name.
func TestMCPBehindLocalProxy(t *testing.T) {
	s := newServer(t)
	admin := s.client(t)
	admin.setup()
	req := s.initializeRequest(admin.token("proxy"))
	req.Host = "mahlzeit.example.com"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestMCPPrefillSkipAndUpdate(t *testing.T) {
	s := newServer(t)
	reader := &testReader{calls: make(chan chan error, 4)}
	s.app.Extractor = reader
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); s.app.RunExtraction(ctx) }()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	owner := s.client(t)
	owner.setup()
	sess, err := s.agent(t, owner.token("Claude"))
	if err != nil {
		t.Fatal(err)
	}
	file := base64.StdEncoding.EncodeToString(pngBytes())

	text, isErr := call(t, sess, "upload_receipt", map[string]any{
		"filename":  "lunch.png",
		"content":   file,
		"date":      "2026-11-05",
		"total":     1250,
		"mealPrice": 890,
		"merchant":  "REWE",
		"note":      "Salat",
	})
	var r struct {
		ID         int64  `json:"id"`
		Status     string `json:"status"`
		Extraction string `json:"extraction"`
		Date       string `json:"date"`
		Total      int64  `json:"total"`
		MealPrice  int64  `json:"mealPrice"`
		Merchant   string `json:"merchant"`
		Note       string `json:"note"`
	}
	if isErr || json.Unmarshal([]byte(text), &r) != nil || r.Status != "pending" || r.Extraction != "off" || r.Date != "2026-11-05" || r.Total != 1250 || r.MealPrice != 890 || r.Merchant != "REWE" || r.Note != "Salat" {
		t.Fatalf("prefilled upload = %s", text)
	}

	text, isErr = call(t, sess, "upload_receipt", map[string]any{
		"filename":       "skip.png",
		"content":        file,
		"skipExtraction": true,
	})
	var skipped struct {
		ID         int64  `json:"id"`
		Extraction string `json:"extraction"`
	}
	if isErr || json.Unmarshal([]byte(text), &skipped) != nil || skipped.Extraction != "off" {
		t.Fatalf("skip upload = %s", text)
	}

	text, isErr = call(t, sess, "upload_receipt", map[string]any{
		"filename": "date-only.png",
		"content":  file,
		"date":     "2026-11-06",
	})
	var partial struct {
		ID         int64  `json:"id"`
		Extraction string `json:"extraction"`
	}
	if isErr || json.Unmarshal([]byte(text), &partial) != nil || (partial.Extraction != "queued" && partial.Extraction != "processing") {
		t.Fatalf("date-only upload = %s", text)
	}
	(<-reader.calls) <- nil
	waitAPIExtraction(t, owner, fmt.Sprintf("/api/receipts/%d", partial.ID), "done")
	text, isErr = call(t, sess, "get_receipt", map[string]any{"id": partial.ID})
	if isErr || !strings.Contains(text, `"date":"2026-11-06"`) {
		t.Fatalf("date-only after read = %s", text)
	}

	text, isErr = call(t, sess, "upload_receipt", map[string]any{
		"filename": "total-only.png",
		"content":  file,
		"total":    780,
	})
	if isErr || json.Unmarshal([]byte(text), &partial) != nil || (partial.Extraction != "queued" && partial.Extraction != "processing") {
		t.Fatalf("total-only upload = %s", text)
	}
	(<-reader.calls) <- nil
	waitAPIExtraction(t, owner, fmt.Sprintf("/api/receipts/%d", partial.ID), "done")
	text, isErr = call(t, sess, "get_receipt", map[string]any{"id": partial.ID})
	if isErr || !strings.Contains(text, `"total":780`) {
		t.Fatalf("total-only after read = %s", text)
	}
	select {
	case <-reader.calls:
		t.Fatal("reader ran for skipped receipt")
	default:
	}

	for _, tc := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"filename": "x.png", "content": file, "date": "11/2026"}, "receipt.date_invalid"},
		{map[string]any{"filename": "x.png", "content": file, "total": -10}, `"max":"100000"`},
		{map[string]any{"filename": "x.png", "content": file, "total": 100001}, `"max":"100000"`},
		{map[string]any{"filename": "x.png", "content": file, "total": 500, "mealPrice": -1}, "receipt.meal_price_negative"},
		{map[string]any{"filename": "x.png", "content": file, "total": 500, "mealPrice": 600}, "receipt.meal_price"},
		{map[string]any{"filename": "x.png", "content": file, "merchant": strings.Repeat("ä", 201)}, "receipt.merchant_too_long"},
	} {
		if text, isErr := call(t, sess, "upload_receipt", tc.args); !isErr || !strings.Contains(text, tc.want) {
			t.Errorf("upload %v = (%v) %s, want %s", tc.args, isErr, text, tc.want)
		}
	}

	text, isErr = call(t, sess, "update_receipt", map[string]any{"id": r.ID, "merchant": "Edeka"})
	if isErr || json.Unmarshal([]byte(text), &r) != nil || r.Merchant != "Edeka" || r.Date != "2026-11-05" || r.Total != 1250 || r.MealPrice != 890 || r.Note != "Salat" {
		t.Fatalf("update_receipt = %s", text)
	}
	if text, isErr := call(t, sess, "update_receipt", map[string]any{"id": r.ID, "mealPrice": 1300}); !isErr || !strings.Contains(text, "receipt.meal_price") {
		t.Errorf("invalid merged mealPrice = %s", text)
	}
	if text, isErr := call(t, sess, "update_receipt", map[string]any{"id": r.ID + 999, "merchant": "X"}); !isErr || !strings.Contains(text, "not_found") {
		t.Errorf("unknown id update = %s", text)
	}

	if st := owner.do("POST", fmt.Sprintf("/api/receipts/%d/check", r.ID), map[string]any{"date": "2026-11-05", "total": 1250, "mealPrice": 890, "merchant": "Edeka", "note": "Salat"}, nil); st != 200 {
		t.Fatalf("check receipt: %d", st)
	}
	if text, isErr := call(t, sess, "update_receipt", map[string]any{"id": r.ID, "merchant": "Aldi"}); !isErr || !strings.Contains(text, "receipt.checked") {
		t.Fatalf("update checked receipt = (%v) %s", isErr, text)
	}
}
