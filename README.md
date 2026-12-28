# wol-esp32

Tiny Go relay so an ESP32 can poll for a Wake-on-LAN command and send the magic packet itself.

- `POST /wake?token=...` → sets a flag for `WOL_TTL` seconds (default 60), replies `ok`
- `GET /poll?token=...` → replies `1` once if the flag is set (and clears it), otherwise `0`
- Missing/wrong token → `403`

Env: `WOL_TOKEN` (required), `WOL_TTL` (default 60), `WOL_PORT` (default 8080).

ESP32 side: poll `GET https://wol.huuhoang.tech/poll?token=...` every few seconds, on `1` send the magic packet to the PC MAC.
