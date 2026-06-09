#!/usr/bin/env bun

const framebuffer = process.env.PAGER_FRAMEBUFFER ?? "/tmp/pageros-playground-frame.svg";
const state = {
  lastButton: "none",
  pressed: new Set<string>(),
  count: 0,
};

function escapeXml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

async function draw(): Promise<void> {
  const pressed = [...state.pressed].join(", ") || "none";
  const now = new Date().toLocaleTimeString();
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="320" height="240" viewBox="0 0 320 240">
  <rect width="320" height="240" fill="#101418"/>
  <rect x="12" y="12" width="296" height="216" rx="10" fill="#182028" stroke="#4cc9a6" stroke-width="2"/>
  <text x="24" y="48" fill="#f2f2f2" font-family="monospace" font-size="22" font-weight="700">Pager Playground</text>
  <text x="24" y="88" fill="#b8c7cf" font-family="monospace" font-size="16">last: ${escapeXml(state.lastButton)}</text>
  <text x="24" y="116" fill="#b8c7cf" font-family="monospace" font-size="16">down: ${escapeXml(pressed)}</text>
  <text x="24" y="144" fill="#b8c7cf" font-family="monospace" font-size="16">events: ${state.count}</text>
  <text x="24" y="196" fill="#f4b860" font-family="monospace" font-size="14">${escapeXml(now)}</text>
</svg>`;
  await Bun.write(framebuffer, svg);
}

async function handleLine(line: string): Promise<void> {
  const [kind, action, button] = line.trim().split(/\s+/);
  if (kind !== "button" || !button) return;

  state.count += 1;
  state.lastButton = `${action} ${button}`;

  if (action === "down") state.pressed.add(button);
  if (action === "up") state.pressed.delete(button);

  console.log(line.trim());
  await draw();
}

await draw();

let buffer = "";
for await (const chunk of Bun.stdin.stream()) {
  buffer += new TextDecoder().decode(chunk);
  const lines = buffer.split("\n");
  buffer = lines.pop() ?? "";

  for (const line of lines) {
    await handleLine(line);
  }
}
