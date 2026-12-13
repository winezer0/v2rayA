# 플래그와 환경 변수

모든 플래그에는 같은 이름의 환경 변수가 있습니다. `--log-level`에 해당하는 환경 변수는 `V2RAYA_LOG_LEVEL`입니다. Linux 서비스 유닛은 `V2RAYA_LOG_FILE`을 설정하고 `/etc/default/v2raya`를 읽습니다. 나머지는 기본값을 유지합니다. 아래 표는 실행 중인 서비스에서 읽어 오며, 실제 적용된 값이 아닌 선언된 기본값을 표시합니다. 기본값이 비어 있으면 시작 시 계산합니다.

## 로컬 비밀번호 없는 로그인

기본적으로 꺼져 있습니다. `--local-auth-bypass` 또는 `V2RAYA_LOCAL_AUTH_BYPASS=true`로 명시적으로 켜세요. 켜면 설정된 TCP 주소와 관계없이 서비스는 `127.0.0.1`에 바인딩하며, Unix 소켓도 함께 설정하면 시작에 실패합니다. 관리자 계정을 만든 뒤 브라우저 요청이 동일 출처이고 TCP 피어가 `127.0.0.1`인 경우에만 로컬 로그인 버튼이 표시됩니다. `Host` 및 전달 헤더만으로 요청 출처를 증명할 수 없습니다. 잘못된 불리언 값은 기존 시작 설정 오류 정책에 따라 처리됩니다.

로컬 로그인은 해당 로그인 과정에서 관리자 암호 입력만 생략하며 표준 JWT 세션을 발급합니다. 보호된 API와 WebSocket 연결에는 여전히 유효한 세션이 필요합니다. 아래 HTTP Basic 인증도 켜져 있으면 웹 UI, API, 로컬 로그인 및 WebSocket 요청에 Basic 인증이 계속 필요합니다.

## HTTP Basic 인증

기본적으로 꺼져 있습니다. `--basic-auth-enable=true` 또는 `V2RAYA_BASIC_AUTH_ENABLE=true`로 켜고, `--basic-auth-username` / `V2RAYA_BASIC_AUTH_USERNAME` 및 `--basic-auth-password` / `V2RAYA_BASIC_AUTH_PASSWORD`로 사용자 이름과 암호를 설정하세요. 켜져 있을 때 두 값은 모두 필수이며 사용자 이름에는 `:`를 사용할 수 없습니다. 설정이 유효하지 않으면 서비스가 시작되지 않습니다. 명령줄과 환경 변수의 동시 설정 우선순위는 프로그램의 기존 규칙을 따릅니다.

켜면 웹 UI와 OPTIONS를 제외한 모든 요청에 HTTP Basic 인증이 필요합니다. API, 로컬 로그인 및 WebSocket 요청도 포함됩니다. 브라우저에 Basic 인증 대화상자가 표시될 수 있습니다. 앱 JWT 세션은 `X-Session-Token` 헤더로 보내며, `Authorization`은 HTTP Basic에 사용됩니다. Basic은 자격 증명을 Base64로 인코딩할 뿐 암호화하지 않으므로 신뢰할 수 없는 네트워크에서는 HTTPS를 사용하세요.

HTTP Basic이 꺼져 있어도 로그인 화면을 표시하기 위해 정적 프런트엔드 파일은 제공됩니다. 보호된 앱 화면과 API 데이터에는 여전히 유효한 세션이 필요합니다.

### API 클라이언트 마이그레이션

앱의 JWT 세션은 `X-Session-Token` 헤더로 보내세요. 이전에 `Authorization` 헤더나 `Authorization` 쿼리 매개변수로 JWT를 보냈던 클라이언트는 변경해야 하며, 해당 형식은 더 이상 허용되지 않습니다. Basic이 켜져 있으면 `Authorization`에는 Basic 자격 증명을 보내고 JWT는 `X-Session-Token`에 별도로 보내세요.

## 훅

`--transparent-hook`은 투명 프록시의 설정 및 해제 전후에 실행할 실행 파일을 지정합니다. 인수로 `--transparent-type=<redirect|tproxy|tun|system_proxy>`, `--stage=<pre-start|post-start|pre-stop|post-stop>`, `--v2raya-confdir=<directory>`를 전달합니다. `--core-hook`은 코어 시작 및 중지 전후에 실행하며, `--stage`와 `--v2raya-confdir`를 전달합니다. **자동 라우트**를 끈 `tun`의 라우트 스크립트는 별도 설정인 **라우트 스크립트 구성**에서 지정합니다.

## 디렉터리

| 항목                                    | 위치                                                                                                                                                                                                                                                            |
| --------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 설정과 `v2raya.db`                      | `--config`. 기본값은 Linux와 macOS에서 `/etc/v2raya`, Windows 서비스에서 `%ProgramData%\SYSTEM\v2rayA`, lite 모드에서 `~/.config/v2raya`(또는 `%AppData%\v2rayA`)                                                                                               |
| 생성된 코어 설정                        | 설정 디렉터리의 `config.json`                                                                                                                                                                                                                                   |
| 규칙 데이터(`geoip.dat`, `geosite.dat`) | `--v2ray-assetsdir`. 지정하지 않으면 XDG 데이터 디렉터리(`/usr/share/v2raya`, `/usr/local/share/v2raya`, `~/.local/share/v2raya`)를 검색하며, 다운로드한 파일은 사용자 데이터 디렉터리에 저장. Windows에서는 설치 프로그램의 `data` 디렉터리 또는 설정 디렉터리 |
| 코어                                    | `--v2ray-bin`. 기본값은 `v2raya`와 같은 디렉터리 또는 `PATH`에 지정된 디렉터리에 있는 `v2raya_core`                                                                                                                                                             |
| 로그                                    | `--log-file` 또는 `V2RAYA_LOG_FILE`, 없으면 콘솔. Linux 시스템 유닛은 `/var/log/v2raya/v2raya.log`, 사용자 유닛은 `~/.local/state/v2raya/v2raya.log`, Windows 설치 프로그램은 `%TEMP%\v2raya.log` 사용                                                          |

## 웹 인터페이스 HTTPS

HTTPS는 기본적으로 꺼져 있습니다. `--https` 또는 `V2RAYA_HTTPS=true`로 켤 수 있습니다. 웹 인터페이스, API, WebSocket은 같은 TCP 포트에서 HTTPS로 제공되며, HTTP 리디렉션용 포트를 따로 열지 않습니다. 인증서 경로를 지정하지 않으면 v2rayA가 `<config>/tls/`에 자체 서명 인증서를 만들고 이후에도 재사용합니다. 사용자 인증서를 쓰려면 `--tls-cert-file`과 `--tls-key-file`을 모두 지정하세요. PEM 형식의 자체 서명 인증서도 허용됩니다. 인증서 경로는 `--https`와 함께 사용해야 하며 HTTPS와 `--socket`은 함께 설정할 수 없습니다. 자동 인증서에는 `localhost`, 루프백 주소와 로컬 네트워크 인터페이스 IP가 포함됩니다. 브라우저는 기본적으로 이 인증서를 신뢰하지 않습니다. 인증서에 포함되지 않은 공용 도메인이나 IP로 접속하려면 해당 이름에 맞는 인증서를 설정하세요. HTTPS를 끄면 기본 HTTP 동작을 유지합니다.
