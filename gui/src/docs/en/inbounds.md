# Inbounds and sharing

An inbound is a port on which the core accepts connections from applications or other devices.

## Built-in inbounds

**Settings → Local Basic Inbound** sets them; 0 closes a proxy inbound and lets the API port be chosen at random.

| Inbound           | Default | Routing                                                            |
| ----------------- | ------- | ------------------------------------------------------------------ |
| SOCKS5            | `20170` | everything through `proxy`                                         |
| HTTP              | `20171` | everything through `proxy`                                         |
| SOCKS5 with rules | off     | the rule port's mode                                               |
| HTTP with rules   | `20172` | the rule port's mode                                               |
| API               | random  | the core's own API, used by v2rayA for statistics and the balancer |

Built-in proxy inbounds listen on 127.0.0.1 by default. **Allow LAN connections** (Settings → Local Basic Inbound) controls built-in proxy, DNS, and transparent-proxy listeners. Built-in SOCKS5/HTTP inbounds accept LAN connections only when valid username/password authentication is enabled; otherwise they remain on loopback. Every custom inbound has its own LAN listener setting; SOCKS/HTTP require a username and password. The API port remains on loopback.

## Custom inbounds

**Settings → Proxy → Additional Custom Inbounds** adds SOCKS, HTTP, Shadowsocks and VMess inbounds with their own port and routing: either a fixed proxy group, or RoutingA rules written for that inbound, with the chosen group as the fallback (`default:` is ignored there). Each inbound independently controls LAN listening. Access to other private-network destinations is allowed by default and follows the selected outbound. Access to this device's loopback and network addresses is blocked by default; enable **Allow access to this device** for an inbound to reach its local services. Use this only for trusted clients because those services can include the v2rayA interface. SOCKS and HTTP require both a username and password. Shadowsocks has its own encryption method, password and UDP toggle; VMess gets a unique client ID automatically. Share creates `socks5://`, `http-proxy://`, `ss://`, or `vmess://` links and QR codes for the address you enter. Two custom inbounds can therefore send traffic to two different groups, and an inbound whose rules end in `network(tcp, udp) -> direct` bypasses the proxy for every application pointed at it.

Share creates `socks5://`, `http-proxy://`, `ss://`, or `vmess://` links and QR codes. Existing entries can be edited; the tag and protocol stay fixed while the other settings can be changed.

The tag is the inbound's name in the core configuration and in `inboundTag(...)` conditions.

## Docker and port mapping

In a container started with `--network=host` the inbounds and the transparent proxy act on the host. With bridge networking, publish port 2017 and the inbound ports you use; enable Allow LAN connections for built-in proxy, DNS, and transparent-proxy listeners and enable LAN listening on each custom inbound you want to expose. The transparent proxy then only sees the container. v2rayA cannot tell whether a mapped port is free on the host. Built-in SOCKS5/HTTP ports accept LAN connections only with valid username/password authentication.
## Built-in authentication and local access

In **Settings → Local Basic Inbound → Ports and authentication**, one optional username and password can protect all enabled built-in SOCKS5 and HTTP inbounds, including the rule ports. The saved password is never shown; leave the password field blank to keep it, or disable authentication and select the clear option to remove it. **Allow access to this device** controls whether those inbounds can reach this device's loopback and network addresses. It is enabled by default to preserve existing behavior. **Allow LAN connections** controls LAN access to the built-in proxy, DNS, and transparent-proxy listeners. Built-in proxy inbounds accept LAN connections only when valid authentication is enabled; otherwise they remain on loopback.

Share actions on the Local Basic Inbound card create links for enabled SOCKS5 and HTTP listeners, including rule ports. Links use the saved authentication setting and current LAN listener scope; sharing does not enable LAN access.
