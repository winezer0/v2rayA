# v2rayA portable bundles

Each bundle contains v2rayA and the matching `v2raya_core` from the same release. The Windows bundles also include Wintun and rule data; Linux bundles include rule data.

Extract the archive to a writable folder and run `start-v2raya.cmd` on Windows or `./start-v2raya.sh` on Linux. The launcher keeps configuration in `config/`, rule data in `data/`, and binds the web panel to `127.0.0.1:2017`. Stop the foreground process to exit.

On Windows, run as administrator to use TUN. On Linux, root is required for TUN and redirect/tproxy modes; an unprivileged launch automatically uses lite mode. The system proxy is changed only if that mode is selected in the dashboard.

# v2rayA 绿色便携包

每个压缩包都包含同一发行版本的 v2rayA 与 `v2raya_core`。Windows 包还包含 Wintun 和规则数据；Linux 包包含规则数据。

将压缩包解压到可写目录后，Windows 运行 `start-v2raya.cmd`，Linux 运行 `./start-v2raya.sh`。启动脚本将配置保存在 `config/`，规则数据保存在 `data/`，管理页面仅监听 `127.0.0.1:2017`。关闭前台进程即可退出。

Windows 使用 TUN 需要管理员权限。Linux 使用 TUN、redirect 或 tproxy 需要 root；普通用户启动时会自动进入 lite 模式。只有在控制面板选择系统代理模式时，程序才会更改系统代理。
