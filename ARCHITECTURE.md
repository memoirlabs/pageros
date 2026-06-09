# PagerOS Architecture

This document is the north star for the repo. It explains what we are building, what we are not building, and how we can run real embedded firmware on a computer without turning this project into a doomed custom ESP32 emulator.

## The Real Goal

PagerOS needs two development loops:

1. A fast software/UI loop for building PagerOS itself.
2. A real firmware loop for running ESP32 Arduino, ESP-IDF, Rust, and other embedded binaries without plugging in the device every time.

Those are related, but they are not the same problem.

For PagerOS, we want a comfortable desktop environment where we can use the thing like a tiny device: screen, buttons, logs, rebuild/restart, maybe snapshots later.

For arbitrary firmware, we need an actual simulator/emulator backend that can execute ESP32 machine code and model enough hardware for the firmware to boot and react to GPIO/display/serial.

The central design rule is:

```txt
PagerOS Workbench orchestrates.
Simulator backends execute real embedded binaries.
```

The workbench can be ours. The ESP32 emulator should not be ours.

## Important Definitions

### Workbench

The desktop environment we build. It provides:

- config picker
- build/run/restart controls
- fake device screen
- keyboard-to-button mapping
- serial/log viewer
- artifacts panel
- backend selection
- project-specific configs

The workbench does not itself emulate an ESP32 CPU.

### Host Mode

Host mode runs ordinary macOS/Linux/Windows programs compiled for the computer. This is the fastest loop for PagerOS UI and app development.

Example:

```txt
PagerOS source -> host build -> native process -> workbench screen/buttons
```

In host mode, our process can receive simple stdin events:

```txt
button down select
button up select
```

and render frames to an image file, socket, shared memory, or later a tighter protocol.

Host mode is not real firmware execution. It is for speed and comfort.

### Firmware Mode

Firmware mode runs binaries built for an ESP32 chip, such as:

- `.elf`
- `.bin`
- `.uf2`
- merged flash images

These binaries cannot run directly on the computer because ESP32 firmware is compiled for Xtensa or RISC-V microcontrollers, not the desktop CPU.

Firmware mode therefore requires a simulator/emulator such as Wokwi or Espressif QEMU.

### Simulator Backend

A backend is an adapter from our config/workbench to a real runner.

Examples:

- `host`: run a local process and talk over stdin/framebuffer.
- `wokwi`: generate Wokwi project files and run Wokwi CLI / VS Code simulation.
- `qemu`: run Espressif QEMU or `idf.py qemu`.
- `hardware`: eventually flash a real device and monitor serial.

The backend owns the ugly details. The workbench presents one consistent UI.

## Why We Are Not Writing An ESP32 Emulator

Running real ESP32 firmware means more than opening a `.bin` file. A usable emulator needs:

- CPU instruction emulation
- flash mapping
- boot ROM behavior
- reset/boot mode behavior
- interrupt controller behavior
- timers
- GPIO
- UART
- SPI/I2C
- display devices
- sometimes WiFi/Bluetooth stubs
- chip-family differences between ESP32, ESP32-S2, ESP32-S3, ESP32-C3, ESP32-C6, etc.

That is a full emulator project. It would consume the repo before PagerOS exists.

Instead, PagerOS should use existing tools:

- Wokwi for board-level simulation and broad firmware compatibility.
- Espressif QEMU for local ESP-IDF/QEMU-compatible execution and debugging.

Our job is to make those feel like one clean workbench.

## Recommended Product Shape

The final tool should feel like a small desktop app:

```txt
Pager Workbench
  configs
  projects
  run button
  rebuild button
  screen
  buttons
  logs
  backend status
```

The current Go device simulator is useful as a v0 local workbench surface. It renders a board, maps buttons, and can drive host processes without making the repo root depend on Bun, Node, Rust, or Go as a universal workspace.

The long-term direction should still be a desktop workbench. The best fit is likely Tauri:

- native desktop app feel
- Rust backend for process/config/filesystem work
- web UI for the screen, controls, logs, and config editing
- lighter than Electron
- easier UI work than a pure `egui` implementation
- lets us reuse the current browser UI/protocol ideas

`egui` is still an option if we later want a pure Rust native UI, but it is probably not the fastest route to a polished workbench with logs, config panes, screen previews, and process management.

## Repo Direction

Current:

```txt
pageros/
  ARCHITECTURE.md
  README.md

  apps/
    go-device-sim/
      # plain-Go fake board/workbench prototype

  configs/
    feather-pager.json
      # editable device config

  pageros/
    # actual PagerOS source later

  rust/
    # Rust/PagerOS implementation track

  research/
    # TinyGo, Wokwi, QEMU, Rust WASM notes

  experiments/
    legacy-bun-playground/
      # first Bun proof-of-concept, kept for reference

  docs/
    playground.md
```

Future:

```txt
pageros/
  apps/
    workbench/
      # Tauri desktop app

  crates/
    pager-runner/
      # config parsing, process management, backend interface

    pager-config/
      # typed config model

  backends/
    host/
    wasm-sim/
    wokwi/
    qemu/

  pageros/
    # actual OS/framework/runtime

  examples/
    hello-host/
    hello-esp32/
    button-test/
    display-test/

  configs/
    pageros-host.toml
    pageros-wokwi.toml
    deskhog-wokwi.toml
    qemu-esp32.toml
```

We do not need to jump to the full layout immediately. The important part is to keep the current simulator small and avoid baking in assumptions that make real firmware backends hard later.

## Run Modes

### 1. Host Mode

Host mode is for normal PagerOS development.

Example config shape:

```toml
[run]
backend = "host"

[program]
cmd = "go run ./examples/echo-buttons"
cwd = "apps/go-device-sim"

[screen]
width = 320
height = 240
scale = 3

[input]
up = "ArrowUp"
down = "ArrowDown"
left = "ArrowLeft"
right = "ArrowRight"
select = "Enter"
back = "Backspace"
```

Input protocol:

```txt
button down <name>
button up <name>
```

Screen output options:

- `none`: no screen, logs/input only
- `image-file`: child writes PNG/SVG/JPEG repeatedly
- `socket`: child streams frames later
- `shared-memory`: possible later for fast framebuffers

Host mode is where PagerOS UI can be iterated quickly without embedded toolchains.

### 2. WASM Simulator Mode

WASM simulator mode copies the useful TinyGo playground idea:

```txt
source code
  -> compile to WebAssembly
  -> run in workbench/browser runtime
  -> simulate board APIs around it
```

This is not real ESP32 binary execution. It is a source-compatible simulation loop.

For TinyGo:

```txt
TinyGo source -> tinygo build -target wasm -> WASM runner -> simulated machine package surface
```

For Rust:

```txt
PagerOS Rust source -> wasm32 build -> WASM runner -> pager-hal-wasm
```

WASM simulator mode is valuable because it is fast, local, inspectable, and browser/workbench friendly. It is the right way to get a TinyGo-style "board in the browser" loop for code we control.

It does not replace Wokwi/QEMU for arbitrary Arduino, ESP-IDF, Rust `no_std`, or vendor firmware binaries.

Future config shape:

```toml
[run]
backend = "wasm-sim"

[wasm]
build = "cargo build --target wasm32-unknown-unknown"
artifact = "target/wasm32-unknown-unknown/debug/pageros.wasm"

[device]
config = "configs/feather-pager.json"
```

### 3. Wokwi Mode

Wokwi mode is the best default for running random ESP32-ish firmware projects.

Use it for:

- Arduino ESP32 projects
- PlatformIO projects
- ESP-IDF projects
- Rust ESP32 projects
- custom `.bin`, `.elf`, or `.uf2` firmware
- simulated buttons, sensors, displays, and serial

Wokwi project files:

```txt
wokwi.toml
diagram.json
firmware.bin / firmware.elf / firmware.uf2
optional scenario YAML
```

The workbench should generate or update these from our config.

Example future config:

```toml
[run]
backend = "wokwi"

[firmware]
elf = "build/pageros.elf"
bin = "build/pageros.bin"

[board]
chip = "esp32-s3"
flash_size = "8MB"
psram_size = "8MB"

[serial]
baud = 115200

[input.up]
key = "ArrowUp"
part = "btn-up"
gpio = 12
active = "low"

[input.select]
key = "Enter"
part = "btn-select"
gpio = 0
active = "low"

[display]
part = "oled1"
kind = "ssd1306"
width = 128
height = 64
```

In Wokwi mode, keyboard events do not go to firmware stdin. They become simulator controls:

```txt
keyboard Enter
  -> workbench backend
  -> Wokwi set-control btn-select pressed = 1
  -> simulated GPIO changes
  -> firmware reads button pin
```

That is the correct mental model. Real firmware expects pins and peripherals, not our host-mode text protocol.

Wokwi can also run automation scenarios that press buttons, set sensors, wait for serial output, and take screenshots. That gives us a path for regression tests.

Relevant docs:

- Wokwi ESP32 simulation: https://docs.wokwi.com/guides/esp32
- Wokwi CLI usage: https://docs.wokwi.com/wokwi-ci/cli-usage
- Wokwi automation scenarios: https://docs.wokwi.com/wokwi-ci/automation-scenarios

### 4. QEMU Mode

QEMU mode is useful for local ESP-IDF-compatible execution and debugging.

Use it for:

- ESP-IDF firmware smoke tests
- lower-level debugging
- boot/log validation
- CI runs that do not need rich board-level parts

Espressif maintains a QEMU fork for ESP32, and ESP-IDF can run applications in QEMU.

Example future config:

```toml
[run]
backend = "qemu"

[qemu]
machine = "esp32"
flash = "build/flash_image.bin"
graphic = true
serial = "stdio"

[input.select]
key = "Enter"
gpio = 0
active = "low"
```

QEMU mode will probably be more limited than Wokwi for displays/buttons/sensors unless we write custom device glue or restrict ourselves to QEMU-supported peripherals.

Relevant docs:

- Espressif QEMU guide: https://docs.espressif.com/projects/esp-idf/en/v5.3/esp32/api-guides/tools/qemu.html
- Rust on ESP QEMU notes: https://docs.esp-rs.org/book/tooling/simulating/qemu.html

### 5. Hardware Mode

Eventually, the workbench can also manage the real board:

```toml
[run]
backend = "hardware"

[hardware]
port = "/dev/cu.usbmodem1101"
baud = 115200
flash = true
monitor = true
```

That gives one UI for:

- host dev
- simulated firmware
- real device flashing

But hardware mode is not needed for the first serious workbench.

## How Real Firmware Binaries Should Be Handled

There are several kinds of ESP32 build artifacts:

### ELF

An `.elf` file contains code plus symbols/debug information. It is useful for debugging and for some simulators.

### App BIN

A plain app `.bin` may only contain the application partition. It often needs a bootloader, partition table, and correct flash offset to boot.

### Merged BIN

A merged `.bin` contains bootloader, partition table, app, and other required flash regions. This is often the easiest artifact to simulate because it looks more like real flash.

### UF2

Some workflows emit `.uf2` firmware. Wokwi can handle UF2 for supported targets.

The workbench should not guess too aggressively. Config should allow explicit paths:

```toml
[firmware]
elf = "build/app.elf"
app_bin = "build/app.bin"
merged_bin = "build/merged-flash.bin"
partition_table = "build/partition-table.bin"
bootloader = "build/bootloader.bin"
offset = "0x10000"
```

Backend adapters can choose what they need.

## Input Model

PagerOS should use logical buttons:

```txt
up
down
left
right
select
back
menu
a
b
```

The workbench maps those logical buttons differently per backend.

### Host Mode

```txt
keyboard -> logical button -> stdin event
```

Example:

```txt
button down select
button up select
```

### Firmware Mode

```txt
keyboard -> logical button -> simulator part/control/GPIO
```

Example:

```txt
Enter -> btn-select pressed -> GPIO0 active low
```

Config should allow both simple and detailed mapping.

Simple:

```toml
[input]
select = "Enter"
```

Detailed:

```toml
[input.select]
key = "Enter"
gpio = 0
active = "low"
pull = "up"
part = "btn-select"
```

## Display Model

Display is the hardest part to make universal.

Host mode is easy because we control the app:

```txt
app writes frame -> workbench displays frame
```

Firmware mode depends on what the simulator supports:

```txt
firmware writes SPI/I2C display commands
simulator models display
workbench shows simulator display or screenshot
```

We should avoid pretending arbitrary firmware display output is always available. It is only available when:

- the simulator supports the display part
- the wiring/config is correct
- the backend exposes a way to view or capture it

For PagerOS itself, we can make this easier by choosing display hardware that Wokwi and/or QEMU can support well.

## Logging Model

Every backend should normalize logs into streams:

```txt
build stdout
build stderr
runtime serial
runtime stderr
backend events
```

The workbench UI should not care whether logs came from:

- a host process
- Wokwi serial
- QEMU serial
- ESP-IDF monitor
- real hardware serial

It should show a timestamped log panel with filtering later.

## Configuration Philosophy

Configs should stay stupid and editable.

The current Go prototype uses JSON so it has no third-party parser dependency. The future shared runner should probably use TOML because it is nicer for hand-edited project configs.

Good:

```toml
[run]
backend = "host"

[program]
cmd = "cargo run -p pageros-host"
```

Good:

```toml
[run]
backend = "wokwi"

[firmware]
bin = ".pio/build/esp32dev/firmware.bin"
elf = ".pio/build/esp32dev/firmware.elf"
```

Bad:

```txt
Huge generated project model that has to be edited through the UI.
```

The workbench can provide a nice editor later, but the source of truth should be a readable config file.

## Development Workflow

### Fast PagerOS UI Work

```txt
edit PagerOS UI
run host config
press keyboard buttons
watch fake screen/logs
repeat quickly
```

This loop should be seconds.

### Firmware Confidence

```txt
build ESP32 firmware
run Wokwi or QEMU config
press simulated buttons
watch serial/display
run scenarios
```

This loop proves the real embedded build works.

### Hardware Validation

```txt
flash Feather
watch same behavior on physical device
fix hardware-specific bugs
```

This loop should happen less often.

## What The Current Playground Is

The current `apps/go-device-sim/` code is a host-mode fake board proof of concept.

It already does useful things:

- reads editable JSON device config
- starts an optional configured command
- renders a fake board/screen graphic
- maps keyboard events
- sends button events to the child process over stdin
- shows pressed state and logs

That is worth keeping, but it should not become the whole architecture.

The next step is to extract its ideas into a backend model:

```txt
Config
  -> Runner
    -> HostBackend
    -> WasmSimBackend
    -> WokwiBackend
    -> QemuBackend
```

## Near-Term Implementation Plan

### Step 1: Clean Up Current Config Shape

Add explicit backend naming:

```toml
[run]
backend = "host"
```

Rename `[io]` to clearer concepts over time:

```toml
[display]
mode = "image-file"
framebuffer = "/tmp/pageros-frame.svg"

[server]
port = 8787
```

Do not break the current demo until the replacement is working.

### Step 2: Add Backend Interface

Create a small internal interface:

```ts
type Backend = {
  start(config): Promise<RunHandle>;
  stop(): Promise<void>;
  sendButton(button: string, pressed: boolean): Promise<void>;
};
```

Host backend uses stdin.

Wokwi backend generates scenario/control calls.

QEMU backend uses whatever input mechanism we can support.

### Step 3: Add Wokwi Project Generation

Given a TOML config, generate:

```txt
.pageros/generated/wokwi/<config-name>/wokwi.toml
.pageros/generated/wokwi/<config-name>/diagram.json
.pageros/generated/wokwi/<config-name>/scenario.yaml
```

The generated files should be inspectable and disposable.

### Step 4: Add CLI Commands

Keep CLI useful before the desktop app exists:

```sh
pager run configs/pageros-host.toml
pager run configs/deskhog-wokwi.toml
pager inspect build/firmware.elf
pager doctor
```

### Step 5: Build The Desktop Workbench

Use the same runner/backends from the CLI.

The desktop UI should not contain the backend logic. It should call the same runner library.

### Step 6: Add Tests And Scenarios

Use host-mode tests for fast logic.

Use Wokwi scenarios for firmware behavior:

```yaml
steps:
  - set-control:
      part-id: btn-select
      control: pressed
      value: 1
  - delay: 100ms
  - set-control:
      part-id: btn-select
      control: pressed
      value: 0
  - wait-serial: "select pressed"
```

## Hard Constraints

1. Real ESP32 binaries require a real emulator/simulator.
2. Host mode is not firmware mode.
3. Keyboard input becomes stdin only in host mode.
4. Keyboard input becomes GPIO/simulator controls in firmware mode.
5. Display capture depends on backend support.
6. The config file should stay readable by a human.
7. The workbench should not lock us into one firmware framework.

## Decision Summary

We should build:

```txt
Pager Workbench
  Tauri desktop app eventually
  CLI runner immediately
  readable configs
  host backend
  Wokwi backend
  QEMU backend
```

We should not build:

```txt
our own ESP32 emulator
browser-only toy forever
fake binary runner that only works for demos
giant framework before PagerOS exists
```

The practical path is:

1. Keep the current Go device simulator working.
2. Add a real backend abstraction.
3. Add WASM simulator mode for code we control.
4. Add Wokwi first for real firmware.
5. Add QEMU second for local/debug workflows.
6. Wrap it in a desktop workbench once the runner model is proven.

That gives us a serious tool: fast enough for PagerOS development, flexible enough for random embedded experiments, and honest about what can and cannot run without real emulation.
