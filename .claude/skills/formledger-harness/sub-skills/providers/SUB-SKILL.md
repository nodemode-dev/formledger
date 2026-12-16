---
name: providers
description: "FormLedger's AI providers and assistant for agents changing them: the C2 providers setting in the settings table, the presets and custom entries, keys only in internal/formsecrets, the routes under /api/providers and /api/assistant, Preferences, Assistant, and the dock's Assistant tab that runs the window's commands as tools. Use when a change touches internal/providers, internal/formsecrets, internal/settings/providers.go, web/src/engine/providers.ts, web/src/ui/prefs-assistant.ts or web/src/ui/dock-tabs.ts."
---

# Providers and the assistant (for changes)

## Purpose

Keep the providers setting in the family's shape and keep keys where they belong.

## Shape

The settings table holds `providers` (`{active, list: [{id, kind, name, base_url, model, key_ref}]}`) and `assistant` (`{enabled}`), JSON text. Presets in order: opencode-zen (OpenCode, `https://opencode.ai/inference/openai/v1`), opencode-go, anthropic, openai, xai, google, openrouter, ollama, lmstudio; then up to 20 custom entries. `key_ref` is `provider:[id]`.

## Keys

- Only `internal/formsecrets`: the system keychain first; without one an AES-GCM file in the data folder whose key lives in the user config folder; on Android sealed with the data key the app hands in.
- Never in the settings table, a log, an error, an answer or a child's environment. A key store error is reported, never read as "no key".
- A key is sent only to its own entry's base URL.

## Routes and guards

All need the owner's signed-in window session (`auth.Session` refuses app tokens), and `/api/agent/call` refuses `/api/providers` and `/api/assistant`. The assistant is off until the owner turns it on.

## The Assistant tab

Offers the window's commands (`engine.commands`) as tools with their typed params, leaves out editing, window, sign-in, token and install commands, and asks the person before running any command whose `mutates` is not false. At most six rounds per message.
