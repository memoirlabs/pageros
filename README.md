# PagerOS

This repo is for two related things:

- `pageros/`: the actual PagerOS work, when we are ready for it.
- `playground/`: a dumb desktop fake device runner for quick software/UI experiments.

The playground does not emulate ESP32 hardware. It opens a small browser-based fake screen, starts whatever command a config file says to run, and maps keyboard input into simple button events.

## Quick Start

```sh
bun run demo
```

Open the URL printed by the command, then press the mapped keys in the browser window.

Default demo keys:

```txt
ArrowUp / ArrowDown / ArrowLeft / ArrowRight
Enter
Backspace
z
x
Escape
```

## Run A Config

```sh
bun run playground run playground/config/default.toml
```

Configs are plain TOML. The important parts are:

```toml
[screen]
width = 320
height = 240
scale = 2
title = "My Fake Device"

[program]
cmd = "bun run examples/hello/main.ts"
cwd = "../.."

[input]
up = "ArrowUp"
down = "ArrowDown"
select = "Enter"

[io]
screen_mode = "image-file"
framebuffer = "/tmp/pageros-playground-frame.svg"
refresh_ms = 100
```

When a key is pressed, the child process receives a line on stdin:

```txt
button down up
button up up
button down select
```

For screen output, the simplest mode is `image-file`: the child process repeatedly writes an image file, and the playground browser refreshes it.
