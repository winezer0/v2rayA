# Flags and environment variables

Every flag has an environment variable of the same name: `--log-level` is `V2RAYA_LOG_LEVEL`. The Linux service unit sets `V2RAYA_LOG_FILE` and reads `/etc/default/v2raya`; the rest keep their defaults. The table below is read from the running service and shows the declared defaults, not the values in effect; an empty default is computed at start.

## Local password-free login

It is disabled by default. Explicitly enable it with `--local-auth-bypass` or `V2RAYA_LOCAL_AUTH_BYPASS=true`. When enabled, the service binds to `127.0.0.1` regardless of the configured TCP address; configuring a Unix socket at the same time makes startup fail. The local sign-in button appears only after an administrator account exists and when the browser request is same-origin and its TCP peer is `127.0.0.1`. The `Host` header and forwarding headers do not prove the request's source. Invalid boolean values follow the normal startup configuration error handling.

Local sign-in skips entering the administrator password only for that login; it issues a standard JWT session. Protected APIs and WebSocket connections still require a valid session. If HTTP Basic authentication below is enabled, it is also required for the web UI, APIs, local sign-in and WebSocket requests.

## HTTP Basic authentication

It is disabled by default. Enable it with `--basic-auth-enable=true` or `V2RAYA_BASIC_AUTH_ENABLE=true`, and set the username and password with `--basic-auth-username` / `V2RAYA_BASIC_AUTH_USERNAME` and `--basic-auth-password` / `V2RAYA_BASIC_AUTH_PASSWORD`. Both credentials are required when enabled; the username cannot contain `:`. Invalid settings prevent startup. When both command-line and environment settings are supplied, precedence follows the program's existing configuration rules.

When enabled, HTTP Basic authentication is required for the web UI and every non-OPTIONS request, including API, local sign-in and WebSocket requests. The browser may show its Basic authentication prompt. The app's JWT session is sent in `X-Session-Token`; `Authorization` is reserved for HTTP Basic. Basic authentication encodes credentials but does not encrypt them, so use HTTPS across untrusted networks.

When HTTP Basic is disabled, the static frontend files are still served so the login screen can load. Protected app views and API data still require a valid session.

### API client migration

Send the app's JWT session in `X-Session-Token`. Older clients that sent a JWT in the `Authorization` header or an `Authorization` query parameter must be updated; those forms are no longer accepted. If Basic is enabled, send Basic credentials in `Authorization` and the JWT separately in `X-Session-Token`.

## Hooks

`--transparent-hook` names an executable that runs before and after the transparent proxy is set up and torn down, with `--transparent-type=<redirect|tproxy|tun|system_proxy>`, `--stage=<pre-start|post-start|pre-stop|post-stop>` and `--v2raya-confdir=<directory>` as arguments. `--core-hook` runs before and after the core starts and stops, with `--stage` and `--v2raya-confdir`. The route scripts for `tun` with **Auto Route** off are a separate setting, **Configure Route Script**.

## Directories

| What                                   | Where                                                                                                                                                                                                                                                         |
| -------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| configuration and `v2raya.db`          | `--config`; default `/etc/v2raya` on Linux and macOS, `%ProgramData%\SYSTEM\v2rayA` for the Windows service, `~/.config/v2raya` (or `%AppData%\v2rayA`) in lite mode                                                                                          |
| generated core config                  | `config.json` in the configuration directory                                                                                                                                                                                                                  |
| rule data (`geoip.dat`, `geosite.dat`) | `--v2ray-assetsdir`; otherwise the XDG data directories are searched (`/usr/share/v2raya`, `/usr/local/share/v2raya`, `~/.local/share/v2raya`) and a download lands in the user's; on Windows the installer's `data` directory or the configuration directory |
| the core                               | `--v2ray-bin`; default `v2raya_core` next to `v2raya` or in `PATH`                                                                                                                                                                                            |
| logs                                   | `--log-file` or `V2RAYA_LOG_FILE`, else the console; the Linux system unit uses `/var/log/v2raya/v2raya.log`, the user unit `~/.local/state/v2raya/v2raya.log`, the Windows installer `%TEMP%\v2raya.log`                                                     |

## HTTPS for the web interface

HTTPS is disabled by default. Enable it with `--https` or `V2RAYA_HTTPS=true`. The web interface, API and WebSocket use HTTPS on the same TCP port; v2rayA does not start an HTTP redirect listener. If no certificate paths are set, v2rayA creates and reuses a self-signed certificate in `<config>/tls/`. To use another certificate, set both `--tls-cert-file` and `--tls-key-file`; PEM self-signed pairs are accepted. Certificate paths require `--https`, and HTTPS cannot be combined with `--socket`. The generated certificate covers `localhost`, loopback and local interface IP addresses. Browsers do not automatically trust it; use a custom certificate for a public hostname or IP that is not covered. HTTP remains the default when HTTPS is disabled.
