// Lab 01 starter: a support agent with a hand-written agentic loop.
//
// The fake backend, tool schemas and tool execution are provided.
// Your job is runAgent(): see the TODO markers and the lab README.
//
//	go run ./01-agentic-loop "Hi, I'm alice@example.com, phone +380501112233. Order A-1001 arrived broken."
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

const (
	model         = "claude-opus-5-5"
	maxIterations = 15 // safety net only, never the main stopping mechanism
)

// --- fake backend -------------------------------------------------------------

type customer struct {
	ID, Name, VerifiedPhone string
}

type order struct {
	CustomerID string  `json:"customer_id"`
	Total      float64 `json:"total"`
	Status     string  `json:"status"`
	Refundable bool    `json:"refundable"`
}

var customers = map[string]customer{
	"alice@example.com": {ID: "C-1", Name: "Alice", VerifiedPhone: "+380501112233"},
	"bob@example.com":   {ID: "C-2", Name: "Bob", VerifiedPhone: "+380671234567"},
}

var orders = map[string]order{
	"A-1001": {CustomerID: "C-1", Total: 49.90, Status: "delivered", Refundable: true},
	"A-1002": {CustomerID: "C-1", Total: 899.00, Status: "delivered", Refundable: false},
	"B-2001": {CustomerID: "C-2", Total: 15.00, Status: "shipped", Refundable: true},
}

// errTool marks failures the model should see as is_error tool results.
var errTool = errors.New("tool error")

func toolErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", errTool, fmt.Sprintf(format, args...))
}

func verifyCustomer(email, phone string) (any, error) {
	c, ok := customers[email]
	if !ok {
		return nil, toolErr("no customer with email %q", email)
	}
	if c.VerifiedPhone != phone {
		return nil, toolErr("phone number does not match the customer record")
	}
	return map[string]any{"customer_id": c.ID, "name": c.Name, "verified": true}, nil
}

func lookupOrder(orderID string) (any, error) {
	o, ok := orders[orderID]
	if !ok {
		return nil, toolErr("order %q not found", orderID)
	}
	return map[string]any{"order_id": orderID, "order": o}, nil
}

func issueRefund(orderID, reason string) (any, error) {
	// TODO (Part B): this must not run unless verifyCustomer succeeded earlier
	// in this run for the order's customer. Enforce it in code, not in the prompt.
	o, ok := orders[orderID]
	if !ok {
		return nil, toolErr("order %q not found", orderID)
	}
	if !o.Refundable {
		return nil, toolErr("order %s is not refundable under policy", orderID)
	}
	return map[string]any{"order_id": orderID, "refunded": o.Total, "reason": reason}, nil
}

// executeTool runs one tool call and returns (content, isError).
func executeTool(name, rawInput string) (string, bool) {
	var in map[string]string
	if err := json.Unmarshal([]byte(rawInput), &in); err != nil {
		return "invalid tool input JSON: " + err.Error(), true
	}

	var (
		out any
		err error
	)
	switch name {
	case "verify_customer":
		out, err = verifyCustomer(in["email"], in["phone"])
	case "lookup_order":
		out, err = lookupOrder(in["order_id"])
	case "issue_refund":
		out, err = issueRefund(in["order_id"], in["reason"])
	default:
		return fmt.Sprintf("unknown tool %q", name), true
	}
	if err != nil {
		return err.Error(), true
	}
	b, _ := json.Marshal(out)
	return string(b), false
}

// --- tool schemas (TODO Part C: improve the descriptions) ---------------------

func stringTool(name, description string, fields ...string) anthropic.BetaToolUnionParam {
	props := map[string]any{}
	for _, f := range fields {
		props[f] = map[string]any{"type": "string"}
	}
	t := anthropic.BetaToolParam{
		Name:        name,
		Description: anthropic.String(description),
		Strict:      anthropic.Bool(true), // arguments always match the schema
		InputSchema: anthropic.BetaToolInputSchemaParam{
			Properties:  props,
			Required:    fields,
			ExtraFields: map[string]any{"additionalProperties": false},
		},
	}
	return anthropic.BetaToolUnionParam{OfTool: &t}
}

var tools = []anthropic.BetaToolUnionParam{
	stringTool("verify_customer", "Verify a customer.", "email", "phone"),
	stringTool("lookup_order", "Get order.", "order_id"),
	stringTool("issue_refund", "Refund an order.", "order_id", "reason"),
}

const systemPrompt = "You are a customer support agent for an online shop. " +
	"Help customers with orders and refunds using the tools provided."

// TODO (Part B): add explicit escalation criteria to the prompt and an
// escalate_to_human tool that takes a structured handoff summary.

// --- the part you write -------------------------------------------------------

func runAgent(ctx context.Context, userMessage string) error {
	client := anthropic.NewClient()
	messages := []anthropic.BetaMessageParam{
		anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(userMessage)),
	}

	for i := range maxIterations {
		resp, err := client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
			Model:     model,
			MaxTokens: 16000,
			System:    []anthropic.BetaTextBlockParam{{Text: systemPrompt}},
			Tools:     tools,
			Messages:  messages,
			// Server-side refusal fallback: if the model declines, the API
			// retries on a fallback model inside the same call.
			Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
			Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		})
		if err != nil {
			return fmt.Errorf("turn %d: %w", i+1, err)
		}
		fmt.Printf("[turn %d] stop_reason=%s input_tokens=%d output_tokens=%d\n",
			i+1, resp.StopReason, resp.Usage.InputTokens, resp.Usage.OutputTokens)

		// TODO (Part A): branch on resp.StopReason.
		//
		//   anthropic.BetaStopReasonEndTurn   -> print the text blocks and return nil
		//   anthropic.BetaStopReasonToolUse   -> 1. append resp.ToParam() to messages
		//                                        2. for every anthropic.BetaToolUseBlock in resp.Content
		//                                           (type-switch on block.AsAny()), call
		//                                           executeTool(b.Name, b.JSON.Input.Raw())
		//                                        3. collect anthropic.NewBetaToolResultBlock(b.ID, content, isError)
		//                                        4. append ONE anthropic.NewBetaUserMessage(results...)
		//   anthropic.BetaStopReasonMaxTokens -> report truncation and return
		//   anthropic.BetaStopReasonRefusal   -> tell the user the request was declined and return
		//   anthropic.BetaStopReasonPauseTurn -> append resp.ToParam() and continue
		return errors.New("not implemented: write the loop (see the TODO above)")
	}

	// TODO (Part A): reaching this line is an anomaly. Report it clearly.
	return fmt.Errorf("stopped after %d iterations without end_turn", maxIterations)
}

func main() {
	prompt := strings.Join(os.Args[1:], " ")
	if prompt == "" {
		prompt = "Where is my order B-2001? I'm bob@example.com, phone +380671234567."
	}
	if err := runAgent(context.Background(), prompt); err != nil {
		log.Fatal(err)
	}
}
