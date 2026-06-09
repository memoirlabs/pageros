#!/usr/bin/env bun

import { dirname, isAbsolute, join, resolve } from "node:path";
import { existsSync } from "node:fs";

type ScreenConfig = {
  width?: number;
  height?: number;
  scale?: number;
  title?: string;
};

type ProgramConfig = {
  cmd?: string;
  cwd?: string;
};

type IoConfig = {
  screen_mode?: "none" | "image-file";
  framebuffer?: string;
  refresh_ms?: number;
  port?: number;
};

type PlaygroundConfig = {
  screen?: ScreenConfig;
  program?: ProgramConfig;
  input?: Record<string, string>;
  io?: IoConfig;
};

type ResolvedConfig = {
  configPath: string;
  screen: Required<ScreenConfig>;
  program: Required<ProgramConfig>;
  input: Record<string, string>;
  io: Required<IoConfig>;
};

const encoder = new TextEncoder();
const DEFAULT_INPUT = {
  up: "ArrowUp",
  down: "ArrowDown",
  left: "ArrowLeft",
  right: "ArrowRight",
  select: "Enter",
  back: "Backspace",
  a: "z",
  b: "x",
  menu: "Escape",
};

function usage(): never {
  console.log(`Usage:
  bun run playground run <config.toml>

Examples:
  bun run playground run playground/config/default.toml
  bun run demo`);
  process.exit(1);
}

function resolveFrom(baseDir: string, value: string): string {
  return isAbsolute(value) ? value : resolve(baseDir, value);
}

async function readConfig(configArg: string): Promise<ResolvedConfig> {
  const configPath = resolve(process.cwd(), configArg);
  if (!existsSync(configPath)) {
    throw new Error(`Config file not found: ${configPath}`);
  }

  const configDir = dirname(configPath);
  const parsed = Bun.TOML.parse(await Bun.file(configPath).text()) as PlaygroundConfig;
  const cwd = resolveFrom(configDir, parsed.program?.cwd ?? ".");

  return {
    configPath,
    screen: {
      width: parsed.screen?.width ?? 320,
      height: parsed.screen?.height ?? 240,
      scale: parsed.screen?.scale ?? 2,
      title: parsed.screen?.title ?? "Pager Playground",
    },
    program: {
      cmd: parsed.program?.cmd ?? "",
      cwd,
    },
    input: parsed.input ?? DEFAULT_INPUT,
    io: {
      screen_mode: parsed.io?.screen_mode ?? "none",
      framebuffer: parsed.io?.framebuffer
        ? resolveFrom(configDir, parsed.io.framebuffer)
        : "",
      refresh_ms: parsed.io?.refresh_ms ?? 100,
      port: parsed.io?.port ?? 8787,
    },
  };
}

function contentTypeFor(path: string): string {
  if (path.endsWith(".svg")) return "image/svg+xml";
  if (path.endsWith(".png")) return "image/png";
  if (path.endsWith(".jpg") || path.endsWith(".jpeg")) return "image/jpeg";
  if (path.endsWith(".gif")) return "image/gif";
  if (path.endsWith(".webp")) return "image/webp";
  return "application/octet-stream";
}

function html(config: ResolvedConfig): string {
  const browserConfig = {
    screen: config.screen,
    input: config.input,
    io: {
      screen_mode: config.io.screen_mode,
      refresh_ms: config.io.refresh_ms,
    },
  };

  return `<!doctype html>
<html>
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>${escapeHtml(config.screen.title)}</title>
    <style>
      :root {
        color-scheme: dark;
        --bg: #171717;
        --panel: #242424;
        --panel-2: #2f2f2f;
        --text: #f0f0f0;
        --muted: #a9a9a9;
        --accent: #4cc9a6;
        --warn: #f4b860;
      }

      * {
        box-sizing: border-box;
      }

      body {
        margin: 0;
        min-height: 100vh;
        display: grid;
        place-items: center;
        background: var(--bg);
        color: var(--text);
        font-family: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      }

      main {
        width: min(96vw, 980px);
        display: grid;
        gap: 16px;
        grid-template-columns: max-content minmax(220px, 1fr);
        align-items: start;
      }

      .device {
        padding: 14px;
        background: #101010;
        border: 1px solid #3b3b3b;
        border-radius: 8px;
      }

      .screen {
        width: ${config.screen.width * config.screen.scale}px;
        height: ${config.screen.height * config.screen.scale}px;
        max-width: calc(100vw - 32px);
        aspect-ratio: ${config.screen.width} / ${config.screen.height};
        display: grid;
        place-items: center;
        overflow: hidden;
        background: #050505;
        border: 1px solid #5a5a5a;
        image-rendering: pixelated;
      }

      .screen img {
        width: 100%;
        height: 100%;
        object-fit: contain;
        image-rendering: pixelated;
      }

      .empty {
        color: var(--muted);
        font-size: 13px;
      }

      .side {
        display: grid;
        gap: 12px;
      }

      .title {
        margin: 0;
        font-size: 18px;
        font-weight: 650;
      }

      .status {
        min-height: 20px;
        color: var(--muted);
        font-size: 13px;
      }

      .buttons {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(94px, 1fr));
        gap: 8px;
      }

      .button {
        min-height: 48px;
        display: grid;
        gap: 2px;
        align-content: center;
        padding: 8px;
        border: 1px solid #464646;
        border-radius: 8px;
        background: var(--panel);
      }

      .button.active {
        border-color: var(--accent);
        background: #173b33;
      }

      .button .name {
        font-size: 13px;
        font-weight: 700;
      }

      .button .key {
        color: var(--muted);
        font-size: 12px;
      }

      @media (max-width: 760px) {
        main {
          grid-template-columns: 1fr;
        }

        .device {
          width: max-content;
          max-width: 100%;
        }
      }
    </style>
  </head>
  <body>
    <main>
      <section class="device">
        <div class="screen" id="screen"></div>
      </section>
      <section class="side">
        <h1 class="title">${escapeHtml(config.screen.title)}</h1>
        <div class="status" id="status">connecting</div>
        <div class="buttons" id="buttons"></div>
      </section>
    </main>

    <script>
      const config = ${JSON.stringify(browserConfig)};
      const screen = document.getElementById("screen");
      const statusEl = document.getElementById("status");
      const buttonsEl = document.getElementById("buttons");
      const keyToButton = new Map();
      const heldKeys = new Set();
      const buttonEls = new Map();
      let ws;

      for (const [button, key] of Object.entries(config.input)) {
        keyToButton.set(key, button);
        keyToButton.set(String(key).toLowerCase(), button);

        const el = document.createElement("div");
        el.className = "button";
        el.innerHTML = '<div class="name"></div><div class="key"></div>';
        el.querySelector(".name").textContent = button;
        el.querySelector(".key").textContent = key;
        buttonsEl.appendChild(el);
        buttonEls.set(button, el);
      }

      function setStatus(text) {
        statusEl.textContent = text;
      }

      function send(action, button) {
        const el = buttonEls.get(button);
        if (el) el.classList.toggle("active", action === "down");
        if (!ws || ws.readyState !== WebSocket.OPEN) return;
        ws.send(JSON.stringify({ type: "button", action, button }));
      }

      function connect() {
        ws = new WebSocket(location.origin.replace("http", "ws") + "/events");
        ws.addEventListener("open", () => setStatus("connected"));
        ws.addEventListener("close", () => {
          setStatus("disconnected");
          setTimeout(connect, 500);
        });
      }

      window.addEventListener("keydown", (event) => {
        const button = keyToButton.get(event.key) || keyToButton.get(event.key.toLowerCase());
        if (!button || heldKeys.has(event.key)) return;
        event.preventDefault();
        heldKeys.add(event.key);
        send("down", button);
      });

      window.addEventListener("keyup", (event) => {
        const button = keyToButton.get(event.key) || keyToButton.get(event.key.toLowerCase());
        if (!button) return;
        event.preventDefault();
        heldKeys.delete(event.key);
        send("up", button);
      });

      function mountScreen() {
        if (config.io.screen_mode !== "image-file") {
          const empty = document.createElement("div");
          empty.className = "empty";
          empty.textContent = "no screen";
          screen.appendChild(empty);
          return;
        }

        const img = document.createElement("img");
        img.alt = "";
        screen.appendChild(img);

        function refresh() {
          img.src = "/frame?t=" + Date.now();
        }

        refresh();
        setInterval(refresh, config.io.refresh_ms);
      }

      mountScreen();
      connect();
      window.focus();
    </script>
  </body>
</html>`;
}

function escapeHtml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

async function start(config: ResolvedConfig): Promise<void> {
  if (!config.program.cmd) {
    throw new Error("Missing [program].cmd in config");
  }

  console.log(`config: ${config.configPath}`);
  console.log(`cwd:    ${config.program.cwd}`);
  console.log(`cmd:    ${config.program.cmd}`);

  const child = Bun.spawn(["sh", "-lc", config.program.cmd], {
    cwd: config.program.cwd,
    env: {
      ...process.env,
      PAGER_FRAMEBUFFER: config.io.framebuffer,
    },
    stdin: "pipe",
    stdout: "inherit",
    stderr: "inherit",
  });

  const sockets = new Set<ServerWebSocket>();
  let port = config.io.port;
  let server: ReturnType<typeof Bun.serve> | undefined;

  for (let attempt = 0; attempt < 20; attempt += 1) {
    try {
      server = Bun.serve({
        port,
        fetch(req, srv) {
          const url = new URL(req.url);

          if (url.pathname === "/events") {
            if (srv.upgrade(req)) return undefined;
            return new Response("websocket upgrade failed", { status: 400 });
          }

          if (url.pathname === "/frame") {
            if (config.io.screen_mode !== "image-file" || !config.io.framebuffer) {
              return new Response("screen disabled", { status: 404 });
            }

            if (!existsSync(config.io.framebuffer)) {
              return new Response("frame not ready", {
                status: 404,
                headers: { "cache-control": "no-store" },
              });
            }

            return new Response(Bun.file(config.io.framebuffer), {
              headers: {
                "content-type": contentTypeFor(config.io.framebuffer),
                "cache-control": "no-store",
              },
            });
          }

          return new Response(html(config), {
            headers: { "content-type": "text/html; charset=utf-8" },
          });
        },
        websocket: {
          open(socket) {
            sockets.add(socket);
          },
          close(socket) {
            sockets.delete(socket);
          },
          message(_socket, message) {
            try {
              const event = JSON.parse(String(message)) as {
                type?: string;
                action?: string;
                button?: string;
              };

              if (
                event.type !== "button" ||
                (event.action !== "down" && event.action !== "up") ||
                !event.button
              ) {
                return;
              }

              child.stdin.write(encoder.encode(`button ${event.action} ${event.button}\n`));
            } catch {
              // Ignore malformed browser messages.
            }
          },
        },
      });
      break;
    } catch (error) {
      if (attempt === 19) throw error;
      port += 1;
    }
  }

  if (!server) {
    throw new Error("Failed to start playground server");
  }

  console.log(`open:   http://localhost:${port}`);
  console.log("events: button down <name> / button up <name>");

  const exitCode = await child.exited;
  for (const socket of sockets) socket.close();
  server.stop(true);
  process.exit(exitCode ?? 0);
}

type ServerWebSocket = Parameters<
  NonNullable<Parameters<typeof Bun.serve>[0]["websocket"]>["open"]
>[0];

const [command, configArg] = Bun.argv.slice(2);
if (command !== "run" || !configArg) usage();

try {
  await start(await readConfig(configArg));
} catch (error) {
  console.error(error instanceof Error ? error.message : error);
  process.exit(1);
}
