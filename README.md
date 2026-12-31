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

The board refreshes every 5 minutes by default. Settings → Auto-refresh → CHANGE offers 1, 2, 3, 5, 10, and 15 minutes. 30 seconds is offered only while an airplanes.live key is active. The chosen interval is saved. Settings shows the approximate automatic calls per day (`86400 / interval`) and notes that manual **REFRESH** also counts toward the daily limit. On adsb.lol, an interval that would exceed 500 calls/day shows a warning. **REFRESH** asks for a new snapshot and is debounced so it cannot break the 1 request/second limit. If a refresh fails, the last data stays on screen and the next tick retries.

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

Live positions come from one of two sources.

If an airplanes.live key is set, the app calls `GET https://api.airplanes.live/v2/point/{lat}/{lon}/{radius_nm}` and sends the key in `X-API-Key`. Set the key in Settings, or export `AIRPLANES_LIVE_API_KEY`. A saved Settings key wins over the environment variable. The key is stored only in the local settings file. A 403 with a key shows `airplanes.live key rejected`.

If no airplanes.live key is set, the app uses adsb.lol: `GET https://api.adsb.lol/v2/point/{lat}/{lon}/{radius}`. That response uses the same v2 `ac` format.

Neither free source can sustain a 30 second refresh for a full day:

- [adsb.lol API limits](https://www.adsb.lol/docs/open-data/api), updated 4 December 2026: no key, 500 requests/day per IP. A free adhoc key is 1,000/day. Over quota returns 429.
- [OpenSky REST API](https://openskynetwork.github.io/opensky-api/rest.html): anonymous users get 400 credits/day. A bounding box of 50 nm around Montréal is under 25 square degrees, so each `/api/states/all` call costs 1 credit. A free Standard account gets 4,000 credits/day, which can cover 2,880 calls, but that needs an OpenSky account and OAuth client. A live call from this environment failed during the TLS handshake.

adsb.lol is the closer no-key fallback: 500 requests/day versus OpenSky's 400 anonymous credits, and it needs no account. A 30 second refresh is 2,880 calls/day and does not fit in 500. The default interval is therefore 5 minutes for every source, about 288 automatic calls/day, which leaves room for manual refreshes. Saved settings that still hold the old 30 second or 180 second defaults migrate to 5 minutes. An interval chosen in Settings is kept. airplanes.live has no daily cap documented in this app, so Settings shows its calls/day and does not invent a limit warning.

A failed update keeps the last flights, switches LIVE to STALE or OFFLINE, and shows `source unavailable` when the active source cannot be reached. Airline, IATA flight number, and route still come from adsbdb, with an in-memory and disk cache.

## Checks

```bash
go vet ./...
go test ./...
just screenshots
bash scripts/check.sh
```

`just screenshots` renders the frontend at 1024×600 with mocked data and checks that nothing overflows and every button is at least 64×64.
