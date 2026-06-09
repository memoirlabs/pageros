# DeskHog Web Game Tester Strategy

## 1. Goal

Build the easiest possible public workflow for people to test DeskHog-style games on a computer without needing a physical DeskHog / ESP32-S3 Feather.

The core idea is **not** to emulate the ESP32-S3. The core idea is to run DeskHog/LVGL game code in the browser by compiling it to WebAssembly and wrapping it in a tiny fake DeskHog runtime.

```txt
DeskHog-style game code
  ↓
DeskHog compatibility shim
  ↓
LVGL browser simulator
  ↓
Emscripten / WebAssembly
  ↓
240×135 browser canvas + fake buttons
```

This gives users a fast way to build, test, and share games without hardware.

## 2. Non-goals

Do **not** build these first:

```txt
ESP32-S3 emulator
CircuitPython emulator
MicroPython emulator
QEMU frontend
Docker-per-user firmware runner
full firmware upload service
custom online IDE
custom auth / database / cloud build platform
```

Those are all heavier than needed.

For DeskHog games, the important runtime is:

```txt
LVGL
240×135 screen
3 buttons
game/card lifecycle
update loop
small asset limits
```

The unimportant hardware details for the first version are:

```txt
ESP32 bootloader
real GPIO registers
SPI display timing
Wi-Fi stack
Bluetooth
FreeRTOS scheduling
battery hardware
OTA partitions
flash layout
```

## 3. Existing tools to reuse

### 3.1 LVGL browser support

LVGL already has a browser path through Emscripten. Its documentation describes `lv_web_emscripten` as a ready-to-use setup for compiling LVGL UIs into browser-capable HTML files.

Source: https://docs.lvgl.io/master/integration/pc/browser.html

### 3.2 Emscripten Docker image

Emscripten provides the `emscripten/emsdk` Docker image. This lets us compile C/C++ to WebAssembly without making users install the full toolchain locally.

Source: https://hub.docker.com/r/emscripten/emsdk

### 3.3 DeskHog hardware facts

DeskHog uses an ESP32-S3 Reverse TFT Feather and a 240×135 color TFT display. That makes the simulator target simple: a 240×135 virtual screen with DeskHog-style input.

Sources:

- https://github.com/PostHog/DeskHog
- https://posthog.com/deskhog

## 4. Easiest product form

The easiest useful public version is a **GitHub template repo**.

Not a hosted SaaS product yet.

Users should be able to do this:

```txt
1. Click "Use this template"
2. Open the repo in GitHub Codespaces or clone locally
3. Edit game/game.cpp
4. Build with Emscripten
5. Publish to GitHub Pages
6. Share the playable URL
```

This avoids building a custom cloud compiler, login system, storage layer, upload service, or sandbox service.

## 5. Recommended repo

Name:

```txt
deskhog-game-template
```

Repo layout:

```txt
deskhog-game-template/
  game/
    game.cpp                 # user edits this
    game.h

  sim/
    deskhog_sim.h            # tiny fake DeskHog API
    deskhog_sim.cpp          # LVGL shell + game lifecycle
    buttons.h
    buttons.cpp

  web/
    index.html               # browser shell
    controls.js              # keyboard/button bridge
    style.css

  third_party/
    lvgl/
    lv_web_emscripten/

  .github/
    workflows/
      build-web.yml

  CMakeLists.txt
  lv_conf.h
  README.md
```

## 6. Runtime model

The fake runtime should act like a minimal DeskHog game/card shell.

It should provide:

```txt
screen root object
LVGL init
240×135 canvas/display
3 DeskHog buttons
setup() lifecycle
update() lifecycle
button_down()
button_up()
optional fake storage later
optional fake logger later
```

The user should not write platform code. The user writes a game class.

```txt
user game
  implements setup/update/button handlers
  uses LVGL to draw
  does not touch ESP32 hardware APIs
```

## 7. Minimal game API

`sim/deskhog_sim.h`:

```cpp
#pragma once

#include "lvgl.h"
#include <stdint.h>

enum DeskHogButton : uint8_t {
    DESKHOG_UP = 0,
    DESKHOG_SELECT = 1,
    DESKHOG_DOWN = 2,
};

class DeskHogGame {
public:
    virtual ~DeskHogGame() = default;

    virtual void setup(lv_obj_t* screen) = 0;
    virtual void update() = 0;

    virtual void button_down(DeskHogButton button) {}
    virtual void button_up(DeskHogButton button) {}
};

extern "C" DeskHogGame* deskhog_game_main();
```

This is intentionally tiny.

The whole point is that game developers only need to know:

```txt
setup(screen)
update()
button_down(button)
button_up(button)
LVGL drawing functions
```

## 8. Example user game

`game/game.cpp`:

```cpp
#include "deskhog_sim.h"

class MyGame : public DeskHogGame {
public:
    lv_obj_t* player = nullptr;
    int y = 60;

    void setup(lv_obj_t* screen) override {
        player = lv_obj_create(screen);
        lv_obj_set_size(player, 20, 20);
        lv_obj_set_pos(player, 110, y);
        lv_obj_set_style_bg_color(player, lv_color_hex(0xffffff), 0);
        lv_obj_set_style_border_width(player, 0, 0);
    }

    void update() override {
        lv_obj_set_pos(player, 110, y);
    }

    void button_down(DeskHogButton button) override {
        if (button == DESKHOG_UP) {
            y -= 4;
        }

        if (button == DESKHOG_DOWN) {
            y += 4;
        }
    }
};

static MyGame game;

extern "C" DeskHogGame* deskhog_game_main() {
    return &game;
}
```

This is enough for a simple playable test.

## 9. Simulator loop

`sim/deskhog_sim.cpp` owns the fake device shell.

Pseudo-code:

```cpp
#include "deskhog_sim.h"
#include "lvgl.h"

static DeskHogGame* active_game = nullptr;

static void game_tick(lv_timer_t* timer) {
    if (active_game) {
        active_game->update();
    }
}

extern "C" void deskhog_button_down(int button) {
    if (active_game) {
        active_game->button_down((DeskHogButton)button);
    }
}

extern "C" void deskhog_button_up(int button) {
    if (active_game) {
        active_game->button_up((DeskHogButton)button);
    }
}

int main() {
    lv_init();

    // LVGL Emscripten/browser display init happens here.
    // The virtual display should be 240×135.

    lv_obj_t* screen = lv_screen_active();

    active_game = deskhog_game_main();
    active_game->setup(screen);

    // Approx 60 FPS.
    lv_timer_create(game_tick, 16, nullptr);

    // Emscripten owns the main browser loop.
    return 0;
}
```

The first implementation should lean on the existing LVGL Emscripten example as much as possible instead of writing a renderer from scratch.

## 10. Browser button bridge

`web/controls.js`:

```js
const map = {
  ArrowUp: 0,
  Space: 1,
  Enter: 1,
  ArrowDown: 2,
};

window.addEventListener("keydown", (event) => {
  const button = map[event.code];

  if (button !== undefined) {
    event.preventDefault();
    Module.ccall("deskhog_button_down", null, ["number"], [button]);
  }
});

window.addEventListener("keyup", (event) => {
  const button = map[event.code];

  if (button !== undefined) {
    event.preventDefault();
    Module.ccall("deskhog_button_up", null, ["number"], [button]);
  }
});
```

Mapping:

```txt
ArrowUp    → DeskHog top button
Space      → DeskHog select button
Enter      → DeskHog select button
ArrowDown  → DeskHog bottom button
```

The browser page should also show clickable buttons:

```txt
[ ▲ ] [ ● ] [ ▼ ]
```

## 11. Build command

Use the official Emscripten Docker image.

```bash
docker run --rm \
  -v "$PWD:/src" \
  -u "$(id -u):$(id -g)" \
  emscripten/emsdk \
  bash -lc "
    emcmake cmake -S . -B build-web
    emmake cmake --build build-web -j
  "
```

Expected output:

```txt
build-web/
  index.html
  index.js
  index.wasm
```

Those files can be served as a static site.

## 12. GitHub Actions build and deploy

`.github/workflows/build-web.yml`:

```yaml
name: Build DeskHog Web Game

on:
  push:
    branches: [main]
  workflow_dispatch:

permissions:
  contents: read
  pages: write
  id-token: write

jobs:
  build:
    runs-on: ubuntu-latest
    container:
      image: emscripten/emsdk:latest

    steps:
      - uses: actions/checkout@v4
        with:
          submodules: recursive

      - name: Configure
        run: emcmake cmake -S . -B build-web

      - name: Build
        run: emmake cmake --build build-web -j

      - name: Prepare site
        run: |
          mkdir -p site
          cp build-web/*.html site/
          cp build-web/*.js site/
          cp build-web/*.wasm site/
          cp -r web/* site/ || true

      - uses: actions/upload-pages-artifact@v3
        with:
          path: site

  deploy:
    needs: build
    runs-on: ubuntu-latest
    steps:
      - uses: actions/deploy-pages@v4
```

This makes every pushed game publishable to GitHub Pages.

## 13. Local development options

### Option A: Docker build only

Best for lowest dependency burden.

```txt
user needs:
  Docker
```

Run:

```bash
./scripts/build-web.sh
./scripts/serve-web.sh
```

### Option B: GitHub Codespaces

Best for zero local setup.

```txt
user needs:
  GitHub account
```

They open the template in Codespaces and build there.

### Option C: Installed Emscripten locally

Best for advanced users.

```txt
user needs:
  emsdk
  cmake
  ninja or make
```

Run:

```bash
emcmake cmake -S . -B build-web
emmake cmake --build build-web -j
```

## 14. What should be simulated first

Version 1 should simulate only:

```txt
screen: 240×135
buttons: up/select/down
framerate: around 60 FPS
LVGL timers
basic logging
basic asset loading compiled into the binary
```

Do not simulate:

```txt
Wi-Fi
API calls
battery
sleep
OTA
real flash partitions
Bluetooth
system settings
full DeskHog menu shell
```

## 15. Allowed includes

For the web tester, game code should stay inside the portable game layer.

Allowed:

```txt
deskhog_sim.h
lvgl.h
stdint.h
stdlib.h
math.h
string.h
```

Blocked for the browser build:

```txt
Arduino.h
WiFi.h
esp_*.h
driver/*.h
freertos/*.h
Adafruit_*.h
SPI.h
Wire.h
```

This prevents people from writing hardware-specific code that cannot run in the browser.

## 16. Game package format

Later, when this becomes more formal, use this game format:

```txt
my-game/
  game.toml
  src/
    game.cpp
  assets/
    player.png
    enemy.png
```

Example `game.toml`:

```toml
name = "My DeskHog Game"
entry = "src/game.cpp"
width = 240
height = 135
fps = 60

[buttons]
up = true
select = true
down = true

[limits]
max_asset_kb = 128
max_heap_kb = 256
```

This should not be necessary for the first template version, but it becomes useful once a hosted builder exists.

## 17. Hosted builder later

After the template works, a real website can use the same build pipeline.

Flow:

```txt
user uploads zip
  ↓
server validates files
  ↓
server runs Emscripten Docker build in a locked-down temp directory
  ↓
outputs HTML/JS/WASM
  ↓
site runs result in sandboxed iframe
  ↓
user gets share link
```

The hosted version should reuse the same repo structure and build command.

Do not invent a second build system.

## 18. Hosted builder security model

If a hosted compiler is added later:

```txt
run builds in temporary containers
disable network access during build when possible
set CPU and memory limits
set hard build timeout
reject blocked includes
reject huge files
scan package size
serve runtime output from an isolated origin or sandboxed iframe
```

The browser preview should run in:

```html
<iframe sandbox="allow-scripts" src="/builds/{id}/index.html"></iframe>
```

No cookies. No auth tokens. No privileged APIs.

## 19. Phased implementation

### Phase 1: Template proof

Build one repo that has:

```txt
LVGL web build
240×135 screen
fake DeskHogGame API
one example game
docker build command
local static preview
```

Success condition:

```txt
A user can clone the repo, run one command, and open a playable LVGL game in a browser.
```

### Phase 2: GitHub Pages publishing

Add:

```txt
GitHub Actions build
GitHub Pages deploy
README instructions
example share URL
```

Success condition:

```txt
A user can click "Use this template", push their game, and get a hosted playable page.
```

### Phase 3: Better DeskHog compatibility

Add stubs:

```txt
fake logger
fake config
fake storage
fake PostHog/API demo responses
fake battery percentage
optional fake status LED
```

Success condition:

```txt
More DeskHog card/game code can compile unchanged or with small changes.
```

### Phase 4: Asset pipeline

Add:

```txt
PNG asset conversion
font conversion
sprite helpers
asset size warnings
```

Success condition:

```txt
Users can add sprites and small game assets without manually converting everything.
```

### Phase 5: Hosted web builder

Add:

```txt
upload game zip
server-side Emscripten build
sandboxed preview iframe
share links
build logs
```

Success condition:

```txt
A non-technical user can upload a DeskHog game package and test it online.
```

### Phase 6: Device export

Add:

```txt
real DeskHog firmware adapter
PlatformIO or ESP-IDF export
firmware/project download
```

Success condition:

```txt
The same game code can be tested in the browser and then exported into a real DeskHog firmware project.
```

## 20. Final recommendation

Build this first:

```txt
DeskHog Web Game Template
```

Using:

```txt
LVGL web Emscripten
emscripten/emsdk Docker image
GitHub Codespaces
GitHub Actions
GitHub Pages
```

Only custom code needed at the start:

```txt
deskhog_sim.h
deskhog_sim.cpp
button bridge
example game
README
GitHub Action
```

This gives people a real way to test DeskHog-style games on their computer while avoiding the huge complexity of ESP32 emulation.

## 21. One-sentence product description

A browser-playable DeskHog game template that compiles LVGL/C++ game cards to WebAssembly and runs them inside a fake 240×135 DeskHog shell with three buttons.
