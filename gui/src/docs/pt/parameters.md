# Opções e variáveis de ambiente

Cada opção tem uma variável de ambiente de mesmo nome: `--log-level` é `V2RAYA_LOG_LEVEL`. A unidade de serviço do Linux define `V2RAYA_LOG_FILE` e lê `/etc/default/v2raya`; as demais mantêm seus padrões. A tabela abaixo é lida do serviço em execução e mostra os valores padrão declarados, não os valores em uso; quando o valor padrão está vazio, ele é calculado na inicialização.

## Acesso local sem senha

Esse recurso vem desativado. Ative-o explicitamente com `--local-auth-bypass` ou `V2RAYA_LOCAL_AUTH_BYPASS=true`. Quando ativado, o serviço passa a escutar em `127.0.0.1`, independentemente do endereço TCP configurado; configurar um socket Unix ao mesmo tempo impede a inicialização. O botão de acesso local só aparece depois da criação de uma conta de administrador e quando a solicitação do navegador é da mesma origem e o par TCP é `127.0.0.1`. Os cabeçalhos `Host` e de encaminhamento não comprovam a origem da conexão. Valores booleanos inválidos seguem a política normal de erro de configuração na inicialização.

O acesso local apenas dispensa a digitação da senha de administrador durante o login e emite uma sessão JWT padrão. APIs protegidas e conexões WebSocket continuam exigindo uma sessão válida. Se a autenticação HTTP Basic abaixo estiver ativada, ela também será exigida para a interface web, APIs, acesso local e WebSocket.

## Autenticação HTTP Basic

Ela vem desativada. Ative com `--basic-auth-enable=true` ou `V2RAYA_BASIC_AUTH_ENABLE=true` e configure usuário e senha com `--basic-auth-username` / `V2RAYA_BASIC_AUTH_USERNAME` e `--basic-auth-password` / `V2RAYA_BASIC_AUTH_PASSWORD`. Os dois valores são obrigatórios quando ativada, e o usuário não pode conter `:`. Uma configuração inválida impede a inicialização. Quando opções de linha de comando e variáveis de ambiente são usadas juntas, vale a prioridade já definida pelo programa.

Quando ativada, HTTP Basic é exigido para a interface web e todas as solicitações, exceto OPTIONS, incluindo APIs, acesso local e WebSocket. O navegador pode exibir a janela de autenticação Basic. A sessão JWT do aplicativo é enviada no cabeçalho `X-Session-Token`; `Authorization` fica reservado ao HTTP Basic. Basic codifica as credenciais em Base64, mas não as criptografa; use HTTPS em redes não confiáveis.

Com o HTTP Basic desativado, os arquivos estáticos da interface ainda são servidos para que a tela de login possa ser carregada. As telas protegidas do aplicativo e os dados da API continuam exigindo uma sessão válida.

### Migração de clientes da API

Envie a sessão JWT do aplicativo em `X-Session-Token`. Clientes antigos que enviavam o JWT no cabeçalho `Authorization` ou no parâmetro de consulta `Authorization` precisam ser atualizados; esses formatos não são mais aceitos. Se o Basic estiver ativado, envie as credenciais Basic em `Authorization` e o JWT separadamente em `X-Session-Token`.

## Hooks

`--transparent-hook` indica um executável que é executado antes e depois da configuração e da remoção do proxy transparente, com `--transparent-type=<redirect|tproxy|tun|system_proxy>`, `--stage=<pre-start|post-start|pre-stop|post-stop>` e `--v2raya-confdir=<directory>` como argumentos. `--core-hook` é executado antes e depois de o núcleo iniciar e parar, com `--stage` e `--v2raya-confdir`. Os scripts de rota para `tun` com **Rota automática** desativada ficam em uma configuração separada, **Configurar script de rota**.

## Diretórios

| Conteúdo                                     | Local                                                                                                                                                                                                                                                                                                |
| -------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| configuração e `v2raya.db`                   | `--config`; padrão `/etc/v2raya` no Linux e no macOS, `%ProgramData%\SYSTEM\v2rayA` para o serviço do Windows, `~/.config/v2raya` (ou `%AppData%\v2rayA`) no modo lite                                                                                                                               |
| configuração gerada do núcleo                | `config.json` no diretório de configuração                                                                                                                                                                                                                                                           |
| dados de regras (`geoip.dat`, `geosite.dat`) | `--v2ray-assetsdir`; caso contrário, a busca usa os diretórios de dados XDG (`/usr/share/v2raya`, `/usr/local/share/v2raya`, `~/.local/share/v2raya`) e os arquivos baixados ficam no diretório de dados XDG do usuário; no Windows, o diretório `data` do instalador ou o diretório de configuração |
| o núcleo                                     | `--v2ray-bin`; padrão `v2raya_core` ao lado de `v2raya` ou em `PATH`                                                                                                                                                                                                                                 |
| registros                                    | `--log-file` ou `V2RAYA_LOG_FILE`, caso contrário, o console; a unidade de sistema do Linux usa `/var/log/v2raya/v2raya.log`, a unidade de usuário usa `~/.local/state/v2raya/v2raya.log`, e o instalador do Windows usa `%TEMP%\v2raya.log`                                                         |

## HTTPS para a interface web

O HTTPS vem desativado. Ative com `--https` ou `V2RAYA_HTTPS=true`. A interface web, a API e o WebSocket usam HTTPS na mesma porta TCP; o v2rayA não abre outra porta HTTP para redirecionamento. Sem caminhos de certificado, o v2rayA gera um certificado autoassinado em `<config>/tls/` e o reutiliza nas próximas execuções. Para usar outro certificado, informe `--tls-cert-file` e `--tls-key-file`; pares PEM autoassinados são aceitos. Os caminhos do certificado exigem `--https`, que não pode ser combinado com `--socket`. O certificado gerado cobre `localhost`, loopback e os IPs das interfaces de rede locais. Os navegadores não confiam nele automaticamente; use um certificado próprio para nomes públicos ou IPs que não estejam cobertos. Com HTTPS desativado, HTTP continua sendo o padrão.
