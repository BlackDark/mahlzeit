# Agents use MCP with personal tokens and few tools

The owner wants an agent such as Claude to look at months and receipts and to file a receipt from a chat. Mahlzeit serves the Model Context Protocol at `/mcp` from the same binary, with the official Go SDK, as Spesen does. A generic REST client on the OpenAPI document was not chosen: hosted agents connect to MCP servers, and one tool per Huma operation would fill the agent's context.

The server is stateless and answers with JSON, not server-sent events. Revision 2026-07-28 removed sessions and replaced server-to-client requests during a call; progress messages, the remaining use of a stream, do not fit calls that take milliseconds. JSON also passes reverse proxies that buffer long responses. Clients of 2025-03-26 and later, which use streamable HTTP, are served the same way; clients of 2024-11-05 need a stream opened beforehand and cannot connect.

The seven tools read months and receipts, upload receipts (optionally with prefilled values and without running the AI reader), and update fields on pending receipts. They return compact JSON once and call `internal/app`, so upload checks, validation, reading and audit are those of the web API. Checking receipts and closing, reopening or paying months stay in the web app, because they change what is paid out and taxed and the employee checks every value ([ADR 0003](0003-llm-reads-receipts.md)).

An agent authenticates with a personal API token shown once and stored as a hash, valid only at `/mcp`. OAuth, which hosted clients such as claude.ai expect, and serving skills over MCP (SEP-2640) can be added later.
