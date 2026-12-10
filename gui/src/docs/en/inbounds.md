# Inbounds and sharing

An inbound is a port on which the core accepts connections from applications or other devices.

## Built-in inbounds

**Settings → Address and Ports** sets them; 0 closes a proxy inbound and lets the API port be chosen at random.

| Inbound           | Default | Routing                                                            |
| ----------------- | ------- | ------------------------------------------------------------------ |
| SOCKS5            | `20170` | everything through `proxy`                                         |
| HTTP              | `20171` | everything through `proxy`                                         |
| SOCKS5 with rules | off     | the rule port's mode                                               |
| HTTP with rules   | `20172` | the rule port's mode                                               |
| VMess with rules  | off     | a VMess inbound for other devices; the page shows its share link   |
| API               | random  | the core's own API, used by v2rayA for statistics and the balancer |

Built-in proxy inbounds and custom SOCKS/HTTP inbounds listen on `127.0.0.1`. **Port Sharing** (Settings → Proxy) makes those listeners listen on all interfaces so phones and other machines on the LAN can use them. A custom Shadowsocks inbound has its own LAN setting, independent of Port Sharing; the API port stays on loopback. On a network you do not trust, add a custom inbound with a username and password for the other devices and close the built-in SOCKS and HTTP ports, which take no password, or block them in the firewall.

## Custom inbounds

**Settings → Custom Inbound Ports** adds SOCKS, HTTP and Shadowsocks inbounds with their own port and routing: either a fixed proxy group, or RoutingA rules written for that inbound, with the chosen group as the fallback (`default:` is ignored there). SOCKS and HTTP can use optional username/password authentication. Shadowsocks has its own encryption method, password, UDP toggle and LAN binding; its Share action creates an `ss://` link and QR code for the address you enter. Two custom inbounds can therefore send traffic to two different groups, and an inbound whose rules end in `network(tcp, udp) -> direct` bypasses the proxy for every application pointed at it.

The tag is the inbound's name in the core configuration and in `inboundTag(...)` conditions.

## Docker and port mapping

In a container started with `--network=host` the inbounds and the transparent proxy act on the host. With bridge networking, publish port 2017 and the inbound ports you use, and turn on Port Sharing so they listen on the container's interfaces; the transparent proxy then only sees the container. v2rayA cannot tell whether a mapped port is free on the host.
