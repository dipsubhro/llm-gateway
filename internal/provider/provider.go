package provider

import "context"

type Message struct {
    Role    string `json:"role"`   
    Content string `json:"content"`
}

type ChatRequest struct {
    Model    string    `json:"model"`
    Messages []Message `json:"messages"`
    MaxTokens int      `json:"max_tokens,omitempty"`
    Stream   bool      `json:"stream,omitempty"`
}

type ChatResponse struct {
    ID      string `json:"id"`
    Model   string `json:"model"`
    Content string `json:"content"`
    Usage   Usage  `json:"usage"`
}

type Usage struct {
    PromptTokens     int `json:"prompt_tokens"`
    CompletionTokens int `json:"completion_tokens"`
    TotalTokens      int `json:"total_tokens"`
}

type Provider interface {
    Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
    Name() string
}