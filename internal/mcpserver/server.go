// Package mcpserver lets agents work with the account's data over the Model
// Context Protocol. It serves streamable HTTP without sessions (revisions
// 2025-03-26 to 2026-07-28) with plain JSON responses at /mcp. Clients of
// 2024-11-05 need a server-sent event stream and cannot connect. A personal
// API token identifies the account; the tools call the same domain services as
// the HTTP API, so ownership checks and audit stay in internal/app.
package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/blackdark/mahlzeit/internal/app"
)

// Path is where the MCP endpoint is served.
const Path = "/mcp"

// maxRequestBytes allows a receipt at the upload limit (25 MiB) in base64.
const maxRequestBytes = 36 << 20

// instructions are sent to every client once; the tool descriptions hold
// the details.
const instructions = `Mahlzeit records meal receipts of one managing shareholder and computes the monthly meal allowance (Essenszuschuss) under German tax rules.
Amounts are integer cents of EUR. Day lines carry rule IDs (R1–R9). Months are open, closed (archived as a PDF report) or paid.
Receipts uploaded here start as pending; you can prefill fields on upload (AI reading is skipped only when skipExtraction is true or both date and total are provided) or update fields on pending receipts with update_receipt. Checking receipts and closing months happen in the Mahlzeit web app; ask the user to do them there.`

// Handler serves MCP for the account, authenticated by an API token.
func Handler(a *app.App, version string, log *slog.Logger) http.Handler {
	server := mcp.NewServer(&mcp.Implementation{Name: "mahlzeit", Version: version}, &mcp.ServerOptions{Instructions: instructions})
	t := &tools{app: a, log: log}
	t.register(server)
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{
		Stateless:           true,
		JSONResponse:        true,
		MaxRequestBodyBytes: maxRequestBytes,
		Logger:              log,
		// The guard against DNS rebinding rejects a reverse proxy on the same
		// host that connects to 127.0.0.1 with the public host name. Every
		// request needs a token, so a rebound page gains nothing.
		DisableLocalhostProtection: true,
	})
	verify := func(ctx context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
		u, err := a.APITokenUser(ctx, token)
		if errors.Is(err, app.ErrUnauthorized) {
			return nil, auth.ErrInvalidToken
		}
		if err != nil {
			return nil, err
		}
		return &auth.TokenInfo{UserID: u.Username, Extra: map[string]any{userKey: u}}, nil
	}
	return auth.RequireBearerToken(verify, &auth.RequireBearerTokenOptions{AllowMissingExpiration: true})(handler)
}

const userKey = "user"

// userOf returns the account the request's token belongs to.
func userOf(req *mcp.CallToolRequest) *app.User {
	if req.Extra == nil || req.Extra.TokenInfo == nil {
		return nil
	}
	u, _ := req.Extra.TokenInfo.Extra[userKey].(*app.User)
	return u
}

type tools struct {
	app *app.App
	log *slog.Logger
}

// handle adapts a domain call to a tool: the result is compact JSON text,
// once. Structured content would send the same data a second time.
func handle[In, Out any](t *tools, call func(context.Context, *app.User, In) (Out, error)) mcp.ToolHandlerFor[In, any] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		u := userOf(req)
		if u == nil {
			return t.fail(ctx, req.Params.Name, app.ErrUnauthorized), nil, nil
		}
		out, err := call(ctx, u, in)
		if err != nil {
			return t.fail(ctx, req.Params.Name, err), nil, nil
		}
		if res, ok := any(out).(*mcp.CallToolResult); ok {
			return res, nil, nil
		}
		b, err := json.Marshal(out)
		if err != nil {
			return t.fail(ctx, req.Params.Name, err), nil, nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}, nil, nil
	}
}

// fail turns an error into a tool error the model can act on. Domain errors
// keep their code and message and are expected (an unknown ID, a rejected
// file), so only the agent sees them; anything else is logged and hidden.
func (t *tools) fail(ctx context.Context, tool string, err error) *mcp.CallToolResult {
	var ae *app.Error
	if !errors.As(err, &ae) {
		t.log.ErrorContext(ctx, "mcp tool failed", "tool", tool, "err", err)
		ae = &app.Error{Code: "internal", Message: "internal error"}
	}
	b, _ := json.Marshal(ae)
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}
}
