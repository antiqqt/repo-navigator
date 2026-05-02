package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type HumanResponder interface {
	Ask(ctx context.Context, question string) (string, error)
}

type AskHuman struct {
	R HumanResponder
}

func NewAskHuman(r HumanResponder) *AskHuman {
	return &AskHuman{R: r}
}

func (a *AskHuman) Name() string { return "ask_human" }
func (a *AskHuman) Description() string {
	return "Blocking question to human operator via CLI or HTTP shim; JSON {\"question\":\"...\"}"
}

type askHumanInput struct {
	Question string `json:"question"`
}

func (a *AskHuman) Execute(input string) (string, error) {
	var in askHumanInput
	if err := json.Unmarshal([]byte(strings.TrimSpace(input)), &in); err != nil {
		return "", fmt.Errorf("decode ask_human JSON: %w", err)
	}
	if a.R == nil {
		return "", fmt.Errorf("no human responder wired")
	}
	answer, err := a.R.Ask(context.TODO(), strings.TrimSpace(in.Question))
	if err != nil {
		return "", err
	}
	return answer, nil
}
