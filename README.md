## AI-Moderated CLI (Go + Gemini)

A tiny command-line tool that:

takes a user prompt,

sends it to Google Gemini with a system prompt,

applies input moderation (blocks) and output moderation (redacts).

This program accepts the API key via a CLI flag (-key), not an environment variable.

## Requirements

Go 1.21+

A valid Gemini API key

## Quick Start
git clone https://github.com/<you>/ai-moderated-cli.git
cd ai-moderated-cli

# Run without building
go run . -key "$GEMINI_API_KEY" -prompt "Explain zero-trust networking"

## Flags
-key (string, required) – Gemini API key.
-prompt (string, required) – User prompt.
