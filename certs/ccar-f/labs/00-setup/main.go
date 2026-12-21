package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const model = "claude-opus-5-5"

type action int

const (
	actFailFast   action = iota // the request itself is wrong or not allowed: repeating it changes nothing
	actRefreshKey               // 401: the credential expired; get a fresh one and retry once
	actRetryLater               // 429, 529, 5xx: the SDK has already retried; fall back or give up
	actTimeout                  // our context deadline passed before an answer arrived
	actNetwork                  // no HTTP response at all: DNS, TLS, dropped connection
)

func (a action) String() string {
	return [...]string{"fail fast", "refresh key", "retry later", "timeout", "network"}[a]
}

type decision struct {
	Action    action
	Status    int
	RequestID string
	Msg       string
}

func (d decision) Error() string {
	s := fmt.Sprintf("[%s] status=%d", d.Action, d.Status)
	if d.RequestID != "" {
		s += " request_id=" + d.RequestID
	}

	return s + ": " + d.Msg
}

func main() {
	client := anthropic.NewClient(option.WithMaxRetries(4))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	requests := []anthropic.MessageNewParams{
		newParams(1024, "Say Hello World"),
		newParams(20, "Please, provide a long answer"),
	}

	failed := false
	for i, params := range requests {
		fmt.Printf("--- request %d\n", i+1)
		if err := send(ctx, client, params); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			failed = true
		}
	}

	if failed {
		os.Exit(1)
	}
}

func newParams(maxTokens int64, text string) anthropic.MessageNewParams {
	return anthropic.MessageNewParams{
		Model:     model,
		MaxTokens: maxTokens,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(text)),
		},
	}
}

func send(ctx context.Context, client anthropic.Client, params anthropic.MessageNewParams) error {
	resp, err := client.Messages.New(ctx, params)
	if err != nil {
		d := classify(err)
		if d.Action != actRefreshKey {
			return d
		}

		key, kerr := freshKey(ctx)
		if kerr != nil {
			return fmt.Errorf("%v; no fresh key: %w", d, kerr)
		}
		resp, err = client.Messages.New(ctx, params, option.WithAPIKey(key))
		if err != nil {
			return classify(err)
		}
	}

	printMessage(resp)

	return nil
}

func classify(err error) decision {
	d := decision{Msg: err.Error()}

	var apiErr *anthropic.Error
	switch {
	case errors.As(err, &apiErr):
		d.Status, d.RequestID = apiErr.StatusCode, apiErr.RequestID
		switch {
		case apiErr.StatusCode == http.StatusUnauthorized:
			d.Action = actRefreshKey
		case apiErr.StatusCode == http.StatusTooManyRequests, apiErr.StatusCode >= 500:
			d.Action = actRetryLater
		default:
			d.Action = actFailFast
		}
	case errors.Is(err, context.DeadlineExceeded):
		d.Action = actTimeout
	default:
		d.Action = actNetwork
	}

	return d
}

func freshKey(ctx context.Context) (string, error) {
	args := strings.Fields(os.Getenv("ANTHROPIC_KEY_COMMAND"))
	if len(args) == 0 {
		return "", errors.New("ANTHROPIC_KEY_COMMAND is not set")
	}

	out, err := exec.CommandContext(ctx, args[0], args[1:]...).Output()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}

func printMessage(resp *anthropic.Message) {
	fmt.Printf("stop_reason: %v\n", resp.StopReason)
	fmt.Printf("input_tokens: %v\n", resp.Usage.InputTokens)
	fmt.Printf("output_tokens: %v\n", resp.Usage.OutputTokens)

	for _, block := range resp.Content {
		switch b := block.AsAny().(type) {
		case anthropic.TextBlock:
			fmt.Printf("text: %s\n", b.Text)
		case anthropic.ThinkingBlock:
			fmt.Printf("thinking: %s\n", b.Thinking)
		case anthropic.ToolUseBlock:
			fmt.Printf("tool_use: %s\n", b.Name)
		}
	}
}
