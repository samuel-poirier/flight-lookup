# Use Wails v3 for the Pi board

The dashboard has to be a fullscreen frameless window on 64-bit Raspberry Pi OS. Wails v3.2.0 is the current stable release and supports linux/arm64 with GTK4 and WebKitGTK 6.0. Wails v2 remains the fallback if v3 is too heavy for 512 MB.

## Considered options

A browser kiosk would be lighter to write, but it would not match the requested Wails desktop app. Wails v2 is the memory fallback, not the first build.
