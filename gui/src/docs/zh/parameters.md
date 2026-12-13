# 启动参数与环境变量

每个参数都有同名的环境变量：`--log-level` 对应 `V2RAYA_LOG_LEVEL`。Linux 的服务单元设置了 `V2RAYA_LOG_FILE` 并读取 `/etc/default/v2raya`；其余保持默认。下表从正在运行的服务读取，显示的是声明的默认值而不是当前生效值；默认值为空的参数在启动时计算。

## 本机免密登录

此功能默认关闭。通过 `--local-auth-bypass` 或 `V2RAYA_LOCAL_AUTH_BYPASS=true` 显式开启。开启后，无论原 TCP 监听地址如何配置，服务都会绑定到 `127.0.0.1`；同时配置 Unix socket 会导致启动失败。必须先创建管理账号，且浏览器请求同源、TCP 对端为 `127.0.0.1`，登录页才会显示本机登录入口。`Host` 和转发头不能单独证明请求来自本机。无效布尔值按现有启动配置错误策略处理。

本机登录只是在登录时免去输入管理员密码，签发的仍是标准 JWT 会话。受保护的 API 和 WebSocket 仍需有效会话。如果同时启用了下方的 HTTP Basic，网页、API、本机登录和 WebSocket 请求仍都必须通过 Basic 认证。

## HTTP Basic 认证

此功能默认关闭。使用 `--basic-auth-enable=true` 或 `V2RAYA_BASIC_AUTH_ENABLE=true` 开启，并通过 `--basic-auth-username` / `V2RAYA_BASIC_AUTH_USERNAME` 和 `--basic-auth-password` / `V2RAYA_BASIC_AUTH_PASSWORD` 设置用户名和密码。开启后两项都必须提供，用户名不能包含 `:`；配置无效时服务拒绝启动。命令行和环境变量同时设置时，优先级遵循程序现有配置规则。

启用后，网页和除 OPTIONS 外的所有请求都需要 HTTP Basic 认证，包括 API、本机登录和 WebSocket 请求。浏览器可能显示 Basic 认证提示框。应用的 JWT 会话通过 `X-Session-Token` 发送；`Authorization` 专用于 HTTP Basic。Basic 认证会对凭据进行 Base64 编码，但不会加密；通过不可信网络访问时请使用 HTTPS。

关闭 HTTP Basic 时，服务器仍会提供前端静态文件以显示登录页；受保护的应用界面和 API 数据仍要求有效会话。

### API 客户端迁移

应用的 JWT 会话令牌必须放在 `X-Session-Token` 请求头中。旧客户端若将 JWT 放在 `Authorization` 请求头或 `Authorization` 查询参数中，需要改用新请求头；旧方式不再接受。启用 Basic 后，`Authorization` 用于 Basic 凭据，JWT 仍单独放在 `X-Session-Token`。

## 钩子

`--transparent-hook` 指定一个可执行文件，在透明代理安装前后和卸载前后执行，参数为 `--transparent-type=<redirect|tproxy|tun|system_proxy>`、`--stage=<pre-start|post-start|pre-stop|post-stop>` 与 `--v2raya-confdir=<目录>`。`--core-hook` 在内核启动前后和停止前后执行，参数为 `--stage` 与 `--v2raya-confdir`。**自动路由**关闭时 `tun` 使用的路由脚本是另一项设置：**配置路由脚本**。

## 目录

| 内容                                   | 位置                                                                                                                                                                                                  |
| -------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 配置与 `v2raya.db`                     | `--config`；默认 Linux 与 macOS 为 `/etc/v2raya`，Windows 服务为 `%ProgramData%\SYSTEM\v2rayA`，lite 模式为 `~/.config/v2raya`（Windows 为 `%AppData%\v2rayA`）                                       |
| 生成的内核配置                         | 配置目录下的 `config.json`                                                                                                                                                                            |
| 规则数据（`geoip.dat`、`geosite.dat`） | `--v2ray-assetsdir`；未指定时按 XDG 数据目录查找（`/usr/share/v2raya`、`/usr/local/share/v2raya`、`~/.local/share/v2raya`），下载的文件放入用户的数据目录；Windows 为安装程序的 `data` 目录或配置目录 |
| 内核                                   | `--v2ray-bin`；默认为 `v2raya` 同目录或 `PATH` 中的 `v2raya_core`                                                                                                                                     |
| 日志                                   | `--log-file` 或 `V2RAYA_LOG_FILE`，未指定时输出到控制台；Linux 系统单元使用 `/var/log/v2raya/v2raya.log`，用户单元使用 `~/.local/state/v2raya/v2raya.log`，Windows 安装程序使用 `%TEMP%\v2raya.log`   |

## 管理界面的 HTTPS

HTTPS 默认关闭。使用 `--https` 或 `V2RAYA_HTTPS=true` 启用后，网页界面、API 和 WebSocket 都通过同一个 TCP 端口提供 HTTPS；v2rayA 不会另开 HTTP 端口做跳转。未指定证书路径时，v2rayA 会在 `<配置目录>/tls/` 中自动生成并复用自签名证书。使用自定义证书时，同时设置 `--tls-cert-file` 和 `--tls-key-file`；接受 PEM 格式的自签名证书。证书路径必须与 `--https` 一起使用，HTTPS 不能与 `--socket` 同时配置。自动生成的证书包含 `localhost`、回环地址和本机网卡 IP。浏览器默认不信任该证书；访问证书未覆盖的公网域名或 IP 时请配置匹配的自定义证书。关闭 HTTPS 时仍使用 HTTP。
