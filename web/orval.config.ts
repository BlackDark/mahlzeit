import { defineConfig } from "orval";

// Generates web/src/api/gen from the Go server's OpenAPI document
// (go run ./cmd/mahlzeit openapi > web/openapi.json). Never edit the output.
export default defineConfig({
  mahlzeit: {
    input: "./openapi.json",
    output: {
      target: "src/api/gen/api.ts",
      schemas: { path: "src/api/gen/model", type: "zod" },
      client: "react-query",
      httpClient: "fetch",
      clean: true,
      // Off by default: an id with `/` or `?` in it would change the path.
      urlEncodeParameters: true,
      override: {
        mutator: { path: "src/lib/http.ts", name: "http" },
        // Both are needed: without the schema argument `http` cannot validate, and Orval does not warn.
        // Not validated even so: plain strings, numbers, booleans and lists of them; pass a schema at the call.
        includeSchemaInArguments: true,
        fetch: { runtimeValidation: true, includeHttpResponseReturnType: false },
        // `["getMonth", month]` instead of the URL, so `["getMonth"]` invalidates every month.
        query: { useOperationIdAsQueryKey: true },
      },
    },
  },
});
