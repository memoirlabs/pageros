# Go Device Sim

This is the plain-Go local fake device environment.

It is intentionally not an ESP32 emulator. It is the local workbench surface where we can:

- load an editable device config
- draw a little board graphic
- map keyboard keys to board buttons
- optionally launch a child process
- send button events to that process over stdin

Run it from this app folder:

```sh
cd apps/go-device-sim
go run . --config ../../configs/feather-pager.json
```

Then open the printed URL.

## Config

Configs are JSON for now so the prototype has no third-party parser dependency. The source of truth is still meant to be simple and hand-editable.

Each button defines its logical name, keyboard key, and position on the rendered board:

```json
{
  "name": "select",
  "label": "OK",
  "key": "Enter",
  "x": 210,
  "y": 610,
  "r": 30
}
```

If `program.cmd` is set, the simulator starts that command and sends input events to stdin:

```txt
button down select
button up select
```

Later this same surface can grow TinyGo/Rust WASM backends and Wokwi/QEMU firmware backends.
