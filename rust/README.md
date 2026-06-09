# Rust Track

This folder is reserved for the Rust/PagerOS implementation path.

The intended shape is:

```txt
pageros-core
  OS logic, UI model, app model

pager-hal
  traits for display, buttons, timers, storage, logging

pager-hal-wasm
  workbench/browser implementation

pager-hal-esp32
  real ESP32 implementation
```

The important idea is that PagerOS should be able to build for more than one target:

- desktop/workbench for fast iteration
- WASM for a TinyGo-style simulator loop
- ESP32 firmware for hardware

Do not put simulator research or Go prototypes here. Keep this folder for actual Rust design and code.
