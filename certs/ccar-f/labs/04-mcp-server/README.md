# Lab 04: an MCP server with well-designed tools

**Covers:** 2.1 tool descriptions · 2.2 structured errors · 2.3 tool distribution · 2.4 MCP configuration
**Scenarios:** S1 customer support, S4 developer productivity

Move lab 01's backend into an MCP server, so any MCP host (Claude Code, Claude Desktop, your own agent) can use it.

## Tasks

1. **Server.**
   - Write a Go MCP server with the official SDK `github.com/modelcontextprotocol/go-sdk`, exposing `verify_customer`, `lookup_order`, `search_orders` and `issue_refund`. Reuse the backend from lab 01.
   - Use the stdio transport.
2. **Descriptions.** Each tool description states:
   - purpose, inputs and output shape;
   - edge cases;
   - how it differs from its sibling (`lookup_order` vs `search_orders`).
3. **Structured errors.** Every failure returns an error result with:
   ```json
   {"errorCategory": "transient|validation|business|permission", "isRetryable": true, "message": "...", "details": {}}
   ```
   - "No orders found" is a **successful** empty result, not an error.
   - "Database unavailable" is a `transient` error (AP07).
4. **Configuration.**
   - Register the server in Claude Code with a project-scoped `.mcp.json`.
   - Read a fake `SHOP_API_TOKEN` from the environment through variable expansion, so the secret never appears in the file.
5. **Behaviour check.** In Claude Code, trigger each error category and watch how Claude reacts:
   - Does it retry transient errors?
   - Does it fix validation errors?
   - Does it explain business errors?
6. **Tool distribution.** Add 10 more dummy tools to the server and see how tool selection changes. Then write in `NOTES.md` how you'd split these tools across agents, or use tool search and deferred loading, instead of exposing them all to one agent (AP08).

## Acceptance criteria

- [ ] `claude mcp list` (or `/mcp`) shows the server as connected.
- [ ] Each error category is reachable and returns the structured shape.
- [ ] `.mcp.json` contains no secret.
- [ ] `NOTES.md` explains the four scopes, the transports, and which you'd use for a team-shared server.

## Hints

- MCP docs and spec: https://modelcontextprotocol.io. Go SDK and examples: https://github.com/modelcontextprotocol/go-sdk
- Claude Code MCP docs (scopes, `.mcp.json`, env expansion, output limits): https://code.claude.com/docs (MCP)
- Test with the MCP Inspector before connecting it to Claude Code.
