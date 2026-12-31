(function () {
  const params = new URLSearchParams(location.search);
  const mode = params.get("mock");
  if (!mode) return;
  if (mode === "live") {
    window.FLIGHT_LOOKUP_LIVE = true;
  }

  const now = new Date();
  const pad = (n) => String(n).padStart(2, "0");
  const stamp = `${pad(now.getHours())}:${pad(now.getMinutes())}:${pad(now.getSeconds())}`;

  const flights = [
    flight("AC", "AC871", "Air Canada", "YUL", "CDG", "Montréal", "Paris", "Boeing 787-9", "C-FNOE", 34000, 478, 48, 1.67, 48, "NE"),
    flight("TS", "TS690", "Air Transat", "YUL", "CUN", "Montréal", "Cancún", "Airbus A321", "C-GTSZ", 9400, 310, 190, 3.67, 190, "S"),
    flight("WS", "WS571", "WestJet", "YYC", "YUL", "Calgary", "Montréal", "Boeing 737", "C-GWJT", 12300, 340, 80, 6.05, 80, "E"),
    flight("AC", "AC414", "Air Canada", "YUL", "YVR", "Montréal", "Vancouver", "Airbus A220", "C-GROV", 28000, 420, 270, 8.4, 300, "NW"),
    flight("PD", "PD431", "Porter", "YTZ", "YUL", "Toronto", "Montréal", "Embraer E195", "C-GKQP", 11000, 290, 60, 12.2, 40, "NE"),
    flight("UA", "UA554", "United", "ORD", "YUL", "Chicago", "Montréal", "Boeing 737", "N12345", 18000, 360, 50, 15.8, 250, "W"),
  ];

  function flight(code, num, airline, origin, dest, oc, dc, ac, reg, alt, spd, track, nm, bearing, compass) {
    return {
      hex: num, callsign: num, flight_number: num, airline_code: code, airline_name: airline,
      origin, destination: dest, origin_city: oc, dest_city: dc, aircraft: ac, registration: reg,
      altitude_ft: alt, speed_kt: spd, track_deg: track, has_track: true, distance_nm: nm,
      bearing_deg: bearing, compass, altitude_text: alt.toLocaleString("en-US") + " ft",
      speed_text: spd + " kt", distance_text: (nm * 1.852).toFixed(1) + " km",
    };
  }

  const settings = {
    location_set: mode !== "startup",
    lat: 45.5017, lon: -73.5673, label: "Montréal, QC",
    radius_nm: mode === "live" ? 50 : 25, units: "aviation",
    refresh_s: mode === "settings-warn" ? 120 : 300,
  };

  function budget() {
    const refresh = settings.refresh_s || 300;
    const calls = Math.floor(86400 / refresh);
    const warning = calls > 500 ? `About ${calls} calls/day exceeds adsb.lol's 500/day limit. Manual REFRESH also counts.` : "";
    return { refresh, calls, warning };
  }

  window.FLIGHT_LOOKUP_MOCK = {
    mode,
    stamp,
    async GetState() {
      const b = budget();
      return {
        settings,
        need_location: mode === "startup",
        source: "adsb.lol",
        source_label: "Data: adsb.lol (free)",
        key_set: false,
        refresh_s: b.refresh,
        calls_per_day: b.calls,
        limit_warning: b.warning,
      };
    },
    async DetectLocation() {
      if (mode === "detect-fail") throw new Error("location detect failed");
      return { Lat: 45.5017, Lon: -73.5673, Label: "Montréal, QC" };
    },
    async GeocodeCity() {
      return { Lat: 45.5017, Lon: -73.5673, Label: "Montréal, QC" };
    },
    async SaveLocation(lat, lon, label, radius) {
      settings.location_set = true;
      settings.lat = lat; settings.lon = lon; settings.label = label; settings.radius_nm = radius;
      return settings;
    },
    async UpdateSettings(radius, units, refresh) {
      settings.radius_nm = radius; settings.units = units; settings.refresh_s = refresh;
      return settings;
    },
    async SetAPIKey(key) {
      settings.api_key = "";
      return {
        settings,
        need_location: false,
        source: key ? "airplanes.live" : "adsb.lol",
        source_label: key ? "Data: airplanes.live (key)" : "Data: adsb.lol (free)",
        key_set: Boolean(key),
        refresh_s: settings.refresh_s,
        calls_per_day: budget().calls,
        limit_warning: key ? "" : budget().warning,
      };
    },
    async RefreshBoard() {
      if (mode === "live") {
        const res = await fetch("/live-snapshot.json");
        return res.json();
      }
      if (mode === "empty") {
        return snap([]);
      }
      if (mode === "error") {
        const s = snap(flights.slice(0, 3));
        s.error = "airplanes.live status 502";
        s.stale = true;
        s.updated_at = new Date().toISOString();
        return s;
      }
      if (mode === "auth") {
        const s = snap(flights.slice(0, 3));
        s.error = "airplanes.live key rejected";
        s.stale = true;
        s.updated_at = new Date().toISOString();
        return s;
      }
      if (mode === "scroll") {
        return snap(flights);
      }
      return snap(flights.slice(0, 3));
    },
    async Quit() {},
  };

  function snap(list) {
    return {
      location_label: "Montréal, QC",
      lat: 45.5017, lon: -73.5673, radius_nm: 25, units: "aviation", refresh_s: settings.refresh_s,
      flights: list, updated_at: new Date().toISOString(), error: "", stale: false,
    };
  }
})();
