---
name: orbel-mcp
description: Use the MCP servers of an Orbel Go API. Use when an agent needs the routes, the OpenAPI document or the checks, or when the API must be callable by AI agents.
---

# MCP

## While writing the project

`.mcp.json` starts `go run ./cmd/orbel mcp`, a stdio server with three tools that answer JSON: `routes`, `openapi`
and `check`. Prefer them to reading files: `routes` lists every route with its input and handler.

## In the API

`.MCP()` on a route makes it a tool of `POST /mcp` for AI agents: `orbel.Get("/products", handler.List).MCP()`
gives the tool `get_v1_products`, with the path parameters and the fields of its input as input schema. A call runs
through the same middlewares of its route, validation, session and handler as an HTTP request. Expose only what an agent should
do.
