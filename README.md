# Flight Lookup

A fullscreen overhead departure board for a Raspberry Pi Zero 2 W and a 7 inch 1024×600 touchscreen. It shows the flights currently passing over a saved location.

The dashboard is a Wails v3.2.0 desktop app. Live positions come from [airplanes.live](https://airplanes.live/api-docs/) at `GET /v2/point/{lat}/{lon}/{radius_nm}`. Airline, IATA flight number, and origin→destination come from [adsbdb](https://www.adsbdb.com/). The app stays at most about one airplanes.live request per second and is meant for a personal non-commercial display.

Wails v3 has no 32-bit ARM target. Use 64-bit Raspberry Pi OS.

## What you need on the Pi

- Raspberry Pi Zero 2 W
- 64-bit Raspberry Pi OS (Debian 13 Trixie), not the 32-bit image
- 7 inch HDMI touchscreen at 1024×600, typically HDMI-A-1 at 1024×600 @ 59.55 Hz
- Network access for the flight APIs

Install the runtime libraries:

```bash
sudo apt update
sudo apt install -y libgtk-4-1 libwebkitgtk-6.0-4 bubblewrap xdg-dbus-proxy
```

To build on the Pi itself, also install:

```bash
sudo apt install -y build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev golang-go
```

Go 1.26 or newer is required. If the distro package is older, install a current Go toolchain from [go.dev](https://go.dev/dl/).

## Build

On a development machine with GTK4, WebKitGTK 6.0, Go, and [just](https://github.com/casey/just):

```bash
just test
just build
just dev
```

`just dev` opens a 1024×600 window. Set `FLIGHT_LOOKUP_WINDOWED=1` or pass `--windowed` to keep that windowed mode. A normal launch is fullscreen and frameless. Escape does not leave fullscreen.

The Pi binary is a linux/arm64 CGO build against GTK4 and WebKitGTK 6.0. On an amd64 machine, `just build-pi` builds that binary in a Debian Trixie arm64 container. Docker and QEMU user-mode emulation must be available. You can also build on the Pi with `just build`.

```bash
just build-pi
```

## Install and run

Copy `bin/flight-lookup` or `bin/flight-lookup-linux-arm64` to the Pi, for example `/home/pi/flight-lookup/flight-lookup`, then:

```bash
chmod +x /home/pi/flight-lookup/flight-lookup
/home/pi/flight-lookup/flight-lookup
```

The first launch shows the location screen. **Detect automatically** asks [ipwho.is](https://ipwho.is/) for the public IP location. If that fails, enter latitude and longitude, or a city. City names are resolved with the [Open-Meteo geocoding API](https://open-meteo.com/en/docs/geocoding-api). Choose a radius of 10, 25, 50, or 100 nm.

Settings are stored in `$XDG_CONFIG_HOME/flight-lookup/settings.json`, usually `~/.config/flight-lookup/settings.json`. The next launch goes straight to the board. Route lookups are cached in memory and in `~/.cache/flight-lookup/routes.json`.

The board refreshes every 30 seconds. **REFRESH** asks for a new snapshot and is debounced so it cannot break the airplanes.live 1 request/second limit. If a refresh fails, the last data stays on screen and the next tick retries.

When more than three flights are overhead, use the large Up and Down buttons. Touch-drag scrolling is unreliable on this panel.

**Settings → EXIT APP** quits cleanly.

## Auto-start fullscreen at login

On Raspberry Pi OS with the desktop, add an autostart entry:

```bash
mkdir -p ~/.config/autostart
cat > ~/.config/autostart/flight-lookup.desktop <<'EOF'
[Desktop Entry]
Type=Application
Name=Flight Lookup
Comment=Overhead departure board
Exec=/home/pi/flight-lookup/flight-lookup
X-GNOME-Autostart-enabled=true
EOF
```

If the session uses labwc, you can also add the same command to `~/.config/labwc/autostart`.

To pin the 7 inch panel to 1024×600, set the HDMI mode in `/boot/firmware/cmdline.txt` or the display settings so HDMI-A-1 is 1024×600.

## Memory

Wails v3 uses GTK4 and WebKitGTK, which is heavy for a Pi Zero 2 W with 512 MB RAM.

Measured on the development VM, not on the Pi:

- Host amd64 windowed run: about 323 MB RSS for the app, plus about 49 MB for `WebKitNetworkProcess` and 165 MB for `WebKitWebProcess` (about 537 MB together).
- linux/arm64 binary under QEMU user-mode: the tree reported about 765 MB RSS. That figure includes QEMU overhead and is not a Pi measurement.

Native Pi Zero 2 W RSS is unmeasured. Measure it on the device after launch. If v3 is too heavy, Wails v2 is the fallback.

## Data notes

Example coordinates in this repository are Montréal city centre, 45.5017, -73.5673. This app is a personal display, not a commercial tracker.

As of late 2026, airplanes.live no longer answers anonymous clients. A request without access returns HTTP 403. Feeders get complimentary access from the public IP of the receiver. Otherwise create a key on [API plans](https://airplanes.live/api-plans/) and export it before launch:

```bash
export AIRPLANES_LIVE_API_KEY=your-key
```

The key is read from the environment. It is never stored in the repository. adsbdb still needs no key.

## Checks

```bash
go vet ./...
go test ./...
just screenshots
bash scripts/check.sh
```

`just screenshots` renders the frontend at 1024×600 with mocked data and checks that nothing overflows and every button is at least 64×64.
