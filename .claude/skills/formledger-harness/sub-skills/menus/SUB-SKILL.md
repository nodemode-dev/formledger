---
name: menus
description: "FormLedger's menus and titlebar for agents changing them: the one MENUS list in web/src/ui/menus.ts that feeds the in-window menu row, the macOS menu bar, the shortcuts, the command palette and the assistant; the own titlebar on Linux and Windows (src-tauri/src/titlebar.rs, web/src/ui/titlebar.ts), the Linux desktop titlebar setting, macOS with no in-window menus, and Android's full menu row. Use when a change adds a menu item, a shortcut or a window command, or touches the titlebar."
---

# Menus and the titlebar (for changes)

## Purpose

Add or change a command once and have it appear everywhere it should, with the titlebar rules intact.

## One list

`MENUS` in `web/src/ui/menus.ts` is the menu list; each item's `id` is a command in the engine's registry (`web/src/engine/commands.ts`, `SHELL_COMMANDS`, or a shell entry in `menus.ts`). `on: "mac"`, `"other"`, `"native"` and `"window"` limit where an item shows. macOS builds its menu bar from the same list (`native-menu.ts`) and `src-tauri/src/menu.rs` mirrors the View menu for the first paint.

## Titlebar

| Platform | Window |
| --- | --- |
| Linux, Windows | `decorations: false`; the menu row is the titlebar: icon, menus, centred title, minimise, maximise or restore, close; drag on empty space, double-click maximises, resize from every edge |
| Linux with "Use the desktop's titlebar" | `decorations: true`; the menus sit in a row under the desktop's titlebar. Kept in the app config folder as `titlebar.json` and read before the window is built |
| macOS | Traffic lights, menus only in the global menu bar; nothing drawn in the window, ever |
| Android | No titlebar; the full menu row on every form factor, touch-sized on tablet and phone, scrolling sideways when narrow |

The mode is decided before the first paint: the shell's initialization script sets `window.__FORMLEDGER_TITLEBAR`, and the start script in `web/index.html` turns it, or `window.__FORM_PLATFORM__`, into `data-titlebar` on the root.
