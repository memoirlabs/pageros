# Legacy Bun Playground

This document describes the first Bun proof-of-concept runner, now located at `experiments/legacy-bun-playground`.

The current default local device simulator is `apps/go-device-sim`.

The playground is intentionally small. It is a configurable fake device shell, not an ESP32 emulator.

It does four things:

1. Reads a TOML config.
2. Starts the configured command.
3. Opens a browser-based fake screen.
4. Sends mapped keyboard events to the child process over stdin.

## Command

```sh
cd experiments/legacy-bun-playground
bun run playground run playground/config/default.toml
```

## Config

```toml
[screen]
width = 320
height = 240
scale = 3
title = "Pager Playground"

[program]
cmd = "bun run examples/hello/main.ts"
cwd = "../.."

[input]
up = "ArrowUp"
down = "ArrowDown"
left = "ArrowLeft"
right = "ArrowRight"
select = "Enter"
back = "Backspace"
a = "z"
b = "x"
menu = "Escape"

[io]
screen_mode = "image-file"
framebuffer = "/tmp/pageros-playground-frame.svg"
refresh_ms = 100
```

## Input Protocol

The child process gets plain text on stdin:

```txt
button down <name>
button up <name>
```

Example:

```txt
button down select
button up select
```

Button names come from the keys in the `[input]` table.

## Screen Modes

### `none`

No framebuffer is displayed. The browser still shows the configured screen size and input state.

```toml
[io]
screen_mode = "none"
```

### `image-file`

The child process writes an image file, and the playground displays it.

```toml
[io]
screen_mode = "image-file"
framebuffer = "/tmp/pageros-playground-frame.svg"
refresh_ms = 100
```

SVG, PNG, JPEG, and GIF all work as long as the browser can display the file.

## Design Rule

Keep experiments configurable. If a project can be started with a shell command and can read stdin, it can be driven by this playground.
