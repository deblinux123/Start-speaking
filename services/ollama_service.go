package services

import (
	"context"
	"errors"
	"fmt"
	"start-speek/config"
	"strings"
	"time"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
)

var ErrEmptyReplay = errors.New("model returned an empty replay")

type OllamaService struct {
	llm    *ollama.LLM
	memory ChatMemory
	cfg    config.Config
}

func NewOllamaService(cfg config.Config, memory ChatMemory) (*OllamaService, error) {
	llm, err := ollama.New(
		ollama.WithServerURL(cfg.OllamaURL),
		ollama.WithModel(cfg.OllamaModel),
		ollama.WithRunnerNumCtx(cfg.MaxToken),
	)

	if err != nil {
		return nil, fmt.Errorf("create ollama client: %w", err)
	}

	return &OllamaService{
		llm:    llm,
		memory: memory,
		cfg:    cfg,
	}, nil
}

func (s *OllamaService) Chat(ctx context.Context, userID uint, userName, message string) (string, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		time.Duration(s.cfg.OllamaTimeoutSec)*time.Second,
	)

	defer cancel()

	history, err := s.memory.Get(ctx, userID)

	if err != nil {
		return "", fmt.Errorf("load memory: %w", err)
	}

	msgs := make([]llms.MessageContent, 0, len(history)+2)
	msgs = append(msgs, llms.TextParts(
		llms.ChatMessageTypeSystem,
		buildSystemPrompt(userName),
	))

	for _, m := range history {
		role := llms.ChatMessageTypeHuman

		if m.Role == RoleAssistant {
			role = llms.ChatMessageTypeAI
		}

		msgs = append(msgs, llms.TextParts(role, m.Content))
	}

	msgs = append(msgs, llms.TextParts(llms.ChatMessageTypeHuman, message))

	resp, err := s.llm.GenerateContent(
		ctx,
		msgs,
		llms.WithMaxTokens(s.cfg.MaxToken),
		llms.WithTemperature(s.cfg.Temprature),
	)

	if err != nil {
		return "", fmt.Errorf("ollama generate: %w", err)
	}
	if len(resp.Choices) == 0 {
		return "", ErrEmptyReplay
	}

	replay := strings.TrimSpace(resp.Choices[0].Content)

	if replay == "" {
		return "", ErrEmptyReplay
	}

	if err := s.memory.Append(
		ctx,
		userID,
		Message{Role: RoleUser, Content: message},
		Message{Role: RoleAssistant, Content: replay},
	); err != nil {
		return "", fmt.Errorf("save memory: %w", err)
	}

	return replay, err
}

func (s *OllamaService) ClearHistory(ctx context.Context, userID uint) error {
	return s.memory.Clear(ctx, userID)
}

func buildSystemPrompt(userName string) string {
	return fmt.Sprintf(`You are a friendly English speaking tutor. The learner's name is %s.
Rules:
- Reply in simple, natural English.
- Keep replies short: 1 to 3 sentences.
- If the learner makes a grammar or word mistake, give the corrected sentence first, then continue the conversation.
- End with one short question to keep the conversation going.
- Write plain text only: no markdown, no bullet points, no emojis.`, userName)
}
