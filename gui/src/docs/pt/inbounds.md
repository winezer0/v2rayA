# Entradas e compartilhamento

Uma entrada é uma porta na qual o núcleo aceita conexões de aplicativos ou de outros dispositivos.

## Entradas integradas

**Configurações → Entrada básica local** define essas entradas; 0 fecha uma entrada de proxy e permite que a porta da API seja escolhida aleatoriamente.

| Entrada           | Padrão     | Roteamento                                                                               |
| ----------------- | ---------- | ---------------------------------------------------------------------------------------- |
| SOCKS5            | `20170`    | tudo pelo `proxy`                                                                        |
| HTTP              | `20171`    | tudo pelo `proxy`                                                                        |
| SOCKS5 com regras | desativada | o modo da porta de regras                                                                |
| HTTP com regras   | `20172`    | o modo da porta de regras                                                                |
| API               | aleatória  | a API do próprio núcleo, usada pelo v2rayA para estatísticas e para o balanceamento      |

As entradas de proxy integradas escutam em 127.0.0.1 por padrão. **Permitir escuta em todas as interfaces de rede** (Configurações → Entrada básica local) controla se os listeners integrados de proxy, DNS e proxy transparente escutam em todas as interfaces. Os inbounds SOCKS5/HTTP integrados só aceitam conexões de outras interfaces quando a autenticação válida por usuário e senha está ativada; caso contrário, permanecem no loopback. Cada entrada personalizada tem sua própria configuração para escutar em todas as interfaces; SOCKS/HTTP exigem usuário e senha. A porta da API permanece no loopback.

## Entradas personalizadas

**Configurações → Proxy → Entradas personalizadas adicionais** adiciona entradas SOCKS, HTTP, Shadowsocks e VMess com porta e roteamento próprios: um grupo de proxy fixo ou regras RoutingA para aquela entrada, com o grupo escolhido como destino quando nenhuma regra corresponder (`default:` é ignorado). O acesso a outros destinos de rede privada é permitido por padrão e segue a saída escolhida. O acesso ao loopback e aos endereços de rede deste dispositivo é bloqueado por padrão; ative **Permitir acesso a este dispositivo** na entrada para alcançar serviços locais. Isso pode expor a interface do v2rayA; habilite apenas para clientes confiáveis. As entradas SOCKS e HTTP exigem usuário e senha. Shadowsocks tem método de criptografia, senha e UDP próprios; VMess recebe um ID de cliente único. Compartilhar cria links `socks5://`, `http-proxy://`, `ss://` ou `vmess://` e um código QR. Duas entradas podem enviar tráfego para grupos diferentes, e uma entrada cujas regras terminam em `network(tcp, udp) -> direct` não usa o proxy para os aplicativos configurados para usá-la.

A opção Compartilhar cria links e códigos QR `socks5://`, `http-proxy://`, `ss://` ou `vmess://`. As entradas existentes podem ser editadas; a tag e o protocolo permanecem fixos, enquanto as outras configurações podem ser alteradas.

A tag é o nome da entrada na configuração do núcleo e nas condições `inboundTag(...)`.

## Docker e mapeamento de portas

Em um contêiner iniciado com `--network=host`, as entradas e o proxy transparente atuam no host. Com a rede em modo bridge, publique a porta 2017 e as portas de entrada que você usa; ative **Permitir escuta em todas as interfaces de rede** para as entradas integradas e a mesma opção em cada entrada personalizada que quiser expor. Nesse caso, o proxy transparente vê apenas o contêiner. O v2rayA não consegue determinar se uma porta mapeada está livre no host. As portas SOCKS5/HTTP integradas só aceitam conexões de outras interfaces com autenticação válida por usuário e senha.
## Autenticação e acesso local dos inbounds integrados

Em **Configurações → Entrada básica local → Portas e autenticação**, defina um usuário e uma senha para todos os inbounds integrados SOCKS5 e HTTP ativos, incluindo as portas com regras. A senha salva nunca é exibida; deixe o campo vazio para mantê-la. Para removê-la, desative a autenticação e selecione a opção de remoção. **Permitir acesso a este dispositivo** controla se esses inbounds podem acessar os endereços de loopback e de rede do dispositivo. A opção vem ativada para preservar o comportamento existente. **Permitir escuta em todas as interfaces de rede** controla se os listeners integrados de proxy, DNS e proxy transparente escutam em todas as interfaces. Os inbounds SOCKS5/HTTP integrados só aceitam conexões de outras interfaces com autenticação válida; caso contrário, permanecem no loopback.

As ações de compartilhamento no cartão Entrada básica local criam links para os listeners SOCKS5 e HTTP ativos, incluindo as portas com regras. Os links usam a autenticação salva e o escopo atual do listener LAN; compartilhar não ativa o acesso pela LAN.
