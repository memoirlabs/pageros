# PagerOS ESP32-S3 Rust Firmware Architecture

This note is about PagerOS, not Crustini specifically.

Crustini can later become one way to author PagerOS apps, but PagerOS should have its own clear firmware/runtime architecture first.

## Recommendation

Use Rust for PagerOS.

Use exactly two serious targets at first:

1. Desktop simulator
2. ESP32-S3 firmware using ESP-IDF Rust

Keep the app layer `no_std`, even if the ESP32-S3 firmware target uses `std` through ESP-IDF.

```txt
pageros-core        no_std
  app trait
  screen buffer
  input buttons
  message/event types
  tiny helpers

pageros-sim         std desktop
  fast local app runner
  screenshot tests
  keyboard/mouse input

pageros-espidf      std ESP-IDF firmware
  Wi-Fi
  display driver
  buttons
  storage
  OTA later
  runs no_std pageros-core apps

crustini optional
  .flour -> generated no_std Rust app using pageros-core
```

## Why ESP-IDF Rust

PagerOS needs Wi-Fi. ESP-IDF is the practical ESP32-S3 path for that.

ESP-IDF is Espressif's C/FreeRTOS SDK. The Rust ESP-IDF ecosystem lets Rust code use that platform. This is usually a `std` Rust environment on ESP32, not a pure bare-metal `no_std` environment.

That is fine.

The firmware/runtime can use `std`. The apps should stay `no_std`.

```txt
ESP-IDF firmware: std is okay
PagerOS app ABI: no_std
Crustini generated apps: no_std
```

A `std` binary can depend on a `no_std` library. That lets PagerOS use practical ESP-IDF Wi-Fi and still keep apps small, portable, and testable.

## Why Not Start With TinyGo

TinyGo is interesting, but it would make PagerOS a different stack.

If PagerOS uses TinyGo, then Crustini's Rust backend becomes awkward. You either need a second Crustini backend that emits Go/TinyGo, or you keep PagerOS apps separate from the Rust app model.

For now, do not add that complexity.

TinyGo can stay a future experiment if the Rust path becomes too painful.

## Why Not Start With esp-hal + Embassy

`esp-hal` plus Embassy is the cleaner embedded Rust architecture if the goal is pure Rust and lower-level control.

But it is more work, especially around Wi-Fi, storage, OTA, drivers, and device bring-up.

PagerOS should be usable and easy to test early. ESP-IDF Rust gives a better first product path.

Possible later split:

```txt
Target 1: pageros-sim
Target 2: pageros-espidf

Future target, only if needed:
pageros-embassy
```

Do not build `pageros-embassy` until the app ABI and hardware surface are stable.

## Core Abstraction

PagerOS apps should depend on a tiny `pageros-core` crate.

Sketch:

```rust
#![no_std]

pub struct Screen<'a> {
    pub width: usize,
    pub height: usize,
    pub pixels: &'a mut [u8],
}

#[derive(Clone, Copy, Default)]
pub struct Buttons {
    pub up: bool,
    pub down: bool,
    pub left: bool,
    pub right: bool,
    pub a: bool,
    pub b: bool,
    pub start: bool,
    pub select: bool,
}

pub enum PagerEvent {
    Tick,
    MessageReceived,
    WifiConnected,
    WifiDisconnected,
}

pub trait PagerApp {
    fn setup(&mut self, screen: &mut Screen<'_>) {
        let _ = screen;
    }

    fn update(&mut self, buttons: Buttons, event: Option<PagerEvent>);

    fn draw(&self, screen: &mut Screen<'_>);
}
```

Keep this app ABI boring. Avoid async in the app trait at first.

PagerOS itself can be async or FreeRTOS-task based internally. Apps should see a simple update/draw model.

## Runtime Shape

The ESP-IDF firmware owns hardware.

```txt
boot
  initialize display
  initialize buttons
  initialize Wi-Fi
  initialize storage
  create app
  call app.setup(screen)

loop
  poll buttons
  poll network/messages
  app.update(buttons, event)
  app.draw(screen)
  flush display
  sleep or wait for next tick
```

The desktop simulator owns fake hardware.

```txt
open desktop window
map keyboard/mouse to Buttons
run same app.setup/update/draw
write screenshots for tests
```

## Display Model

Start with an indexed framebuffer:

```txt
u8 per pixel
0..255 palette/index value
```

PagerOS can map that differently per display:

- monochrome display: threshold or palette map to black/white
- grayscale display: map index to brightness
- color display: map index to RGB565 or RGB888

Do not expose display driver details to apps.

## Wi-Fi Model

PagerOS firmware should own Wi-Fi completely.

Apps should not call ESP-IDF Wi-Fi APIs directly.

Instead, expose small events and maybe a message inbox:

```rust
pub enum PagerEvent {
    WifiConnected,
    WifiDisconnected,
    MessageReceived,
}
```

Later:

```rust
pub struct Inbox {
    pub unread_count: u8,
}

pub struct Outbox {
    // constrained send API
}
```

Keep networking out of the first app ABI unless the first PagerOS demo truly needs it.

## Where Crustini Fits

Crustini should target `pageros-core`, not ESP-IDF.

```txt
.flour app
  -> Crustini compiler
  -> generated no_std Rust
  -> impl pageros_core::PagerApp
```

That generated app should run unchanged in:

- `pageros-sim`
- `pageros-espidf`

Crustini should not know about Wi-Fi, FreeRTOS, ESP-IDF, Embassy, or display drivers.

## Build Flow

Desktop app iteration:

```bash
cargo run -p pageros-sim -- examples/hello-pager
```

ESP32-S3 firmware:

```bash
cargo build -p pageros-espidf
```

Crustini later:

```bash
rx bake --target pageros examples/hello-pager/app.flour
cargo run -p pageros-sim -- examples/hello-pager
cargo build -p pageros-espidf
```

The exact commands can change, but the separation should stay:

```txt
Crustini bakes app Rust.
PagerOS builds firmware or simulator.
```

## First Milestone

Build this before adding more targets:

1. `pageros-core` with `Screen`, `Buttons`, `PagerEvent`, `PagerApp`.
2. `pageros-sim` that runs one hardcoded demo app on desktop.
3. `pageros-espidf` that boots on ESP32-S3 and clears/draws to the real display.
4. Button input wired into both sim and device.
5. One shared app crate that runs on both sim and ESP32-S3.
6. Wi-Fi connect status exposed as a simple event or status field.

Only after that should Crustini target PagerOS directly.

## Decision

Use:

```txt
Rust
ESP-IDF Rust for ESP32-S3 firmware
no_std pageros-core for apps
desktop simulator for iteration
Crustini later as an app-authoring language
```

Avoid for now:

```txt
TinyGo backend
Embassy target
multiple firmware abstractions
apps calling ESP-IDF directly
network APIs inside the first app trait
```

