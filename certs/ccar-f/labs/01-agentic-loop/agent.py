"""Lab 01 starter: a support agent with a hand-written agentic loop.

The data, tool schemas and tool execution are provided.
Your job is run_agent(): see the TODO markers and the lab README.
"""

import json
import sys

import anthropic

MODEL = "claude-opus-5-5"
MAX_ITERATIONS = 15  # safety net only, never the main stopping mechanism

# --- fake backend -------------------------------------------------------------

CUSTOMERS = {
    "alice@example.com": {"id": "C-1", "name": "Alice", "verified_phone": "+380501112233"},
    "bob@example.com": {"id": "C-2", "name": "Bob", "verified_phone": "+380671234567"},
}

ORDERS = {
    "A-1001": {"customer_id": "C-1", "total": 49.90, "status": "delivered", "refundable": True},
    "A-1002": {"customer_id": "C-1", "total": 899.00, "status": "delivered", "refundable": False},
    "B-2001": {"customer_id": "C-2", "total": 15.00, "status": "shipped", "refundable": True},
}


class ToolError(Exception):
    """Raised by a tool when the call cannot be completed."""


def verify_customer(email: str, phone: str) -> dict:
    customer = CUSTOMERS.get(email)
    if customer is None:
        raise ToolError(f"No customer with email {email!r}.")
    if customer["verified_phone"] != phone:
        raise ToolError("Phone number does not match the customer record.")
    return {"customer_id": customer["id"], "name": customer["name"], "verified": True}


def lookup_order(order_id: str) -> dict:
    order = ORDERS.get(order_id)
    if order is None:
        raise ToolError(f"Order {order_id!r} not found.")
    return {"order_id": order_id, **order}


def issue_refund(order_id: str, reason: str) -> dict:
    # TODO (Part B): this must not run unless verify_customer succeeded
    # earlier in this run for the order's customer. Enforce it in code.
    order = lookup_order(order_id)
    if not order["refundable"]:
        raise ToolError(f"Order {order_id} is not refundable under policy.")
    return {"order_id": order_id, "refunded": order["total"], "reason": reason}


HANDLERS = {
    "verify_customer": verify_customer,
    "lookup_order": lookup_order,
    "issue_refund": issue_refund,
}

# --- tool schemas (TODO Part C: improve the descriptions) ---------------------

TOOLS = [
    {
        "name": "verify_customer",
        "description": "Verify a customer.",
        "strict": True,
        "input_schema": {
            "type": "object",
            "properties": {
                "email": {"type": "string"},
                "phone": {"type": "string"},
            },
            "required": ["email", "phone"],
            "additionalProperties": False,
        },
    },
    {
        "name": "lookup_order",
        "description": "Get order.",
        "strict": True,
        "input_schema": {
            "type": "object",
            "properties": {"order_id": {"type": "string"}},
            "required": ["order_id"],
            "additionalProperties": False,
        },
    },
    {
        "name": "issue_refund",
        "description": "Refund an order.",
        "strict": True,
        "input_schema": {
            "type": "object",
            "properties": {
                "order_id": {"type": "string"},
                "reason": {"type": "string"},
            },
            "required": ["order_id", "reason"],
            "additionalProperties": False,
        },
    },
]

SYSTEM = (
    "You are a customer support agent for an online shop. "
    "Help customers with orders and refunds using the tools provided."
    # TODO (Part B): add explicit escalation criteria and the escalate_to_human tool.
)


def execute_tool(name: str, tool_input: dict) -> tuple[str, bool]:
    """Run one tool. Returns (content, is_error)."""
    handler = HANDLERS.get(name)
    if handler is None:
        return f"Unknown tool {name!r}.", True
    try:
        return json.dumps(handler(**tool_input)), False
    except ToolError as exc:
        return str(exc), True


# --- the part you write -------------------------------------------------------


def run_agent(user_message: str) -> None:
    client = anthropic.Anthropic()
    messages = [{"role": "user", "content": user_message}]

    for iteration in range(MAX_ITERATIONS):
        response = client.beta.messages.create(
            model=MODEL,
            max_tokens=16000,
            system=SYSTEM,
            tools=TOOLS,
            messages=messages,
            # Server-side refusal fallback: if the model declines, the API
            # retries on a fallback model inside the same call.
            betas=["server-side-fallback-2026-07-01"],
            fallbacks="default",
        )
        print(f"[turn {iteration + 1}] stop_reason={response.stop_reason} usage={response.usage}")

        # TODO (Part A): branch on response.stop_reason.
        #   "end_turn"   -> print the final text blocks and return
        #   "tool_use"   -> append the assistant turn (all of response.content),
        #                   run every tool_use block with execute_tool(),
        #                   append ONE user message with all tool_result blocks
        #                   ({"type": "tool_result", "tool_use_id": ..., "content": ..., "is_error": ...})
        #   "max_tokens" -> report truncation and return
        #   "refusal"    -> tell the user the request was declined and return
        #   "pause_turn" -> append the assistant turn and continue
        raise NotImplementedError("Write the loop: see the TODO above.")

    # TODO (Part A): reaching this line is an anomaly. Log it clearly.


if __name__ == "__main__":
    prompt = " ".join(sys.argv[1:]) or "Where is my order B-2001? I'm bob@example.com, phone +380671234567."
    run_agent(prompt)
