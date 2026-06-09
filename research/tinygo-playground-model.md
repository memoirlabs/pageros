# TinyGo Playground Model

TinyGo is useful to study because its playground is close to the kind of local workbench we want.

The important trick is not that it runs ESP32 firmware binaries in the browser. It does not. The trick is:

```txt
source code
  -> compile to WebAssembly
  -> run that WASM in the browser
  -> simulate the board surface around it
```

That means the simulator only needs to provide the hardware API surface the program expects: pins, wires, LEDs, display devices, serial, timers, and so on.

For PagerOS, the equivalent Rust path would be:

```txt
PagerOS Rust source
  -> compile to wasm32 for workbench simulation
  -> compile to ESP32 target for real hardware
```

For arbitrary firmware binaries, this is not enough. Real `.bin`, `.elf`, and `.uf2` ESP32 artifacts still need Wokwi, QEMU, or another real emulator/simulator backend.

## What We Should Copy

- separate UI from simulator core
- editable board/device definitions
- visible board graphic
- pins/buttons/devices represented as simulator objects
- runner isolated from UI
- message passing between UI, runner, and simulator

## What We Should Not Assume

- that WASM simulation proves exact ESP32 behavior
- that arbitrary Arduino/ESP-IDF/Rust firmware can run this way
- that one language should own the whole repo

TinyGo is a reference model and maybe a useful experiment track, not a reason to abandon Rust or Wokwi/QEMU.
