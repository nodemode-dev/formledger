# Manual: Agents and the Assistant

AI agents can do in FormLedger what you can do at the window, with your say before anything that moves money, deletes or changes people. This page covers the agent dock, the Assistant, agents connected from outside, and the command line. Deeper notes: `docs/ledger/agents.md` and `docs/ledger/cli.md`; the developer side is [[Agents-and-MCP]].

## The agent dock (desktop)

**View > Agent Dock** (Ctrl+J, Cmd+J), or the robot button at the top right, opens a panel beside the books. Preferences > Agents > Show the agent dock turns it off or on.

| Tab | What it is |
| --- | --- |
| Shell | A terminal on this computer |
| Claude Code, Codex, OpenCode, Grok Build, Cursor, Antigravity, Ollama | Each program in its own tab when it is installed. Each tab gets its own write-scoped app token, so `formledger cli` and FormLedger's MCP tools work in it at once |
| Assistant | Chat with the AI provider you chose (below) |

Programs that are not on your computer are listed under **Not found**. A missing program has an **Install** button under More agents, which runs its maker's installer in a tab with the command shown, and opens the program when it is done. Grok Build needs its own sign-in.

On Windows the terminals need Windows 10 version 1809 or newer.

## The Assistant

1. Preferences > Assistant: choose a **Provider** (OpenCode, OpenCode Go, Anthropic, OpenAI, xAI, Google, OpenRouter, Ollama, LM Studio, or **Add provider** for your own with a Name and a Base URL), its **Model** (**Show models** lists them), and **Save key**. Ollama and LM Studio on this computer need no key.
2. The owner ticks **Turn on the assistant**. It is off until then.
3. **View > Assistant** opens its tab in the dock.

Type in "Message to the assistant" and **Send**. The Assistant works through the window's own commands; before one that changes the books it shows the command with **Run it** and **Skip**. If it says it is off or has no model, open Assistant settings. What you type goes to the provider you chose, with its key. Keys are kept in the system keychain (macOS Keychain, Windows Credential Manager, a Linux Secret Service); where there is none, in an encrypted file only you can read, whose key lives in your config folder.

## What waits for your yes

Posting, cancelling, allocating, amending, confirming and deleting; locking and unlocking periods; inviting people, withdrawing invitations, the app lock, signing out, closing or reloading the window. These open a Consent dialog in the window: **Deny**, **Allow once** or **Always allow** (for that kind of action from that agent, until FormLedger restarts). With no window open they are refused. The rule holds whichever way the agent goes: the MCP tools, `formledger cli` in its terminal, or a request of its own to the server.

Never reachable by agents: signing in, setting up, unlocking, accepting invitations, claiming the books, app tokens and the dock's terminals. A read-only token stays read-only.

## Agents from outside the dock

1. Account > App tokens: **Make token** with the scope "write, for an agent" (or read). It is shown once. A plain write token becomes an agent's token as soon as an agent uses it over MCP, so give a script of your own a separate one.
2. Add FormLedger's MCP server to the agent. For Claude Code:

```sh
claude mcp add formledger -e FORMLEDGER_TOKEN=fl_... -- /path/to/formledger run mcp
```

The agent then sees the books and the window's commands; what it changes shows in the window at once.

## The command line

`./formledger cli` (or `bin/formledger cli`, `formledger.bat cli` on Windows) is a client of the running server with an app token in `FORMLEDGER_TOKEN`. It prints JSON, or a table with `--table`:

```sh
./formledger cli --help     # every command
./formledger cli token      # how to make an app token
./formledger cli whoami     # the user and role behind the token
```

## On Android

The dock offers the Assistant, Ollama on a computer on your network (or in Termux) by its address, and Claude Code, Codex, OpenCode and Grok Build inside Termux once Termux reports them. Terminals do not run on Android. See [[Manual-Android]].

## Related

[[User-Manual]] · [[Agents-and-MCP]] · [[Manual-Setup-People-and-Security]]
