# Orval generates the TypeScript client

Replaces Hey API from [0001](0001-stack-and-separate-app.md). Hey API 0.99.0 crashes on TypeScript 7 and needed its own workspace package on TypeScript 6. Orval runs on the app's TypeScript, so `web/orval.config.ts` and one dev dependency replace that package.

`web/src/lib/http.ts` sends every request, throws the API's error body and validates responses with the generated Zod schemas.

These settings fail without an error when removed; `http.test.ts` covers the first two:

- `includeSchemaInArguments` with `runtimeValidation`: responses are no longer validated.
- `urlEncodeParameters`: path parameters go into the URL unencoded.
- `useOperationIdAsQueryKey`: keys become whole URLs, so `["getMonth"]` no longer invalidates the cached months.

## Considered Options

- Stay on Hey API until it supports TypeScript 7: works, at the cost of the separate package.
