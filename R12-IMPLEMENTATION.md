# R12 — núcleo de filtragem DNS e HTTPS 443

Versão comercial V1.0 Beta1. Candidata ARM64/AMD64. Base exata R11 publicada: b3e0e8080e77b36f3cd5ffdb031964577c3f7cfd. Main permanece catálogo R10 até aceite.

## Evidência física preliminar
Consulta de inventário via Arthur GPT confirmou Munich RB5009 com app-jekitik-r11-test, R11, IP 192.168.190.205. Em DEV-01 TCP 8443, 53 e 80 conectaram; UDP 53 retornou RCODE 5 REFUSED, sem resposta A. Isso comprova listeners acessíveis, não prova resolução autorizada, regras em produção ou a capability efetiva dentro do RouterOS. Nenhuma alteração administrativa realizada. Não houve login no JekiTik nem mudança de ACL.

## Implementação
- HTTPS padrão 443; listener aberto com a capability temporária R11. JEKITIK_LISTEN permite alternativa explícita (ex.: 0.0.0.0:8443); falha de bind registra erro e não muda de porta automaticamente. A exposição de 8443 alternativa em Apps requer ajustar o YAML explicitamente. Certificados e dados persistentes preservados pelo código.
- R11 mantém diagnóstico, UID/GID 65532, desired/applied, cache, ACL e serviço DNS inicialmente desligado.
- Monitoramento: novo evento would_block, não bloqueia; incluído em consultas permitidas, separado de bloqueios efetivos.
- Filtragem ativa: aplicação de regras existentes e novas em consultas UDP/TCP, cache e aliases; escopo por IP/CIDR e regra temporal semanal. Fuso JEKITIK_TIMEZONE, padrão America/Sao_Paulo.
- Precedência revisada: CIDR correspondente mais específico, horário aplicável antes de estático no mesmo CIDR, domínio exato > sufixo mais longo > aplicativo > categoria; exceção allow ganha empate. Em seguida regras globais se não houver regra de escopo correspondente. Atenção: R11 tinha allow amplo prevalecendo sobre qualquer bloqueio global. Revise políticas existentes antes de migrar. Ainda não há políticas obrigatórias de segurança separadas.
- Catálogo ampliado em 11 serviços (35 no total), incluindo webmail, nuvem, IA, jogos e redes sociais. Cobertura parcial, não listas completas. Não promete isolamento de YouTube Shorts.
- UI: controles por aplicativo; contadores reais da amostra de até 200 eventos por app/categoria, resumo total retido, aviso explícito de modo ativo, regras semanais no serviço, teste de política por IP e data/hora, não gera tráfego ou eventos. Cache RouterOS mantido separado. Regras por IP não equivalem à identidade permanente de dispositivo.
- YAML de bancada universal: portas 443 TCP, 53 TCP/UDP, 80 TCP; usuário não root, API nativa padrão, segredos e volumes separados. Não exige NAT adicional no funcionamento básico.

## Testes reais em software
DEV-01: namespace isolado, threshold 1024, CapBnd=CapPrm=0x400, CapEff=0 fora do bind. Sem capability reproduziu EACCES 53/80; com capability TLS 443 com certificado confiado, UDP/TCP 53 e HTTP 80, bloqueio e restart aprovados. TestR12WireAppPolicies usa duas origens de loopback, políticas opostas Instagram/YouTube, UDP/TCP e upstream de teste, monitor would_block, atualização de política sem restart e persistência. TestR12SpecificityAndSchedule testa exceção, precedência, meia-noite, CIDR inválido. Não são dois dispositivos físicos.
CI deve validar build, navegador, Linux restritivo e OCI em ambas arquiteturas antes da publicação.

## Matriz de escopo do prompt
| Prioridade | Entrega / estado |
|---|---|
| P01 | HTTPS 443 implementado e testado Linux |
| P02 | R11 física: listeners verificados; resolução de cliente autorizado, R12 física, capability interna e rollback pendentes |
| P03 | modos e would_block implementados/testados |
| P04 | categorias catálogo parcial, política real e contadores amostra; cobertura de segurança ampla pendente |
| P05 | catálogo e controles por aplicativo, testes reais |
| P06 | domínio exato/sufixo e exceções existentes, precedência corrigida; justificativa e importação em massa pendentes |
| P07 | listas externas, atualização atômica, SSRF, benchmarks pendentes |
| P08 | regras reais por IP/CIDR; identidade MAC/inventário e atualização após DHCP pendentes |
| P09 | perfis e grupos persistentes pendentes |
| P10 | regras DNS semanais por CIDR, atravessam meia-noite; integração ao módulo Horários e feriados pendentes |
| P11 | motor central e teste por IP/horário; política obrigatória de segurança, grupos e rastreamento completo de candidatos pendentes |
| P12 | apenas recomendações operacionais; proteção contra evasão automatizada pendente |
| P13 | página HTTP R11 preservada; personalização logo/cor e HTTPS informativo próprio pendentes |
| P14 | totais reais retidos, ranking últimas 200 consultas, contadores; séries temporais, períodos e logotipos específicos pendentes |
| P15 | histórico real e auditoria de regra corrigida; CSV, atribuição ao dispositivo e auditoria expandida pendentes |
| P16 | prévia DHCPv4/rollback R11 preservada; IPv6, detecção completa e homologação física pendentes |
| P17 | limites e privilégio mínimo preservados, testes restritivos; benchmarks físicos e extensos pendentes |
| P18 | UI React existente e novas seções; validação física iOS/iPad/PWA e UX completa pendentes |

Não declarar homologação integral. Não alterar DHCP, NAT, firewall, ThreatGuard ou containers existentes. Instalação independente somente após CI e conferência de digest. Promoção do catálogo somente após aceite físico e autorização.

## Publicação candidata R12 — 09/12/2026, 14:51 UTC

A imagem `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r12` foi publicada. [CI 48327897009](https://github.com/andersonmarinm/jekitik/actions/runs/48327897009): verify, ARM64, AMD64 e publish aprovados.

- Fonte exata: [d3ee5a57021a2d17750102c6434617340164c451](https://github.com/andersonmarinm/jekitik/tree/d3ee5a57021a2d17750102c6434617340164c451)
- Índice OCI: `sha256:7318b15a87abc8995f994342c365e8e7e12bf1ad4fd869b3c1df9adf535f0267`
- ARM64: `sha256:33cb8bc1ac798a44a6952bdeb155c8e9a8233bbcfcf730d4332735ede119cba4`
- AMD64: `sha256:4ffc2b64d5ff9721fa41ff59c7190fe791367a2ac1eced967a39e7a1fa704cfb`
- Conferência independente no GHCR: hashes dos manifests e config, revisão, UID/GID 65532 e portas 443 TCP, 53 UDP/TCP, 80 TCP confirmados. R11 e R10 preservadas, digests anteriores conferidos.
- Rollback R11: `sha256:33d271c3019f76a85635088fed3bf76fd52728114f6e06a5bdad8135a5cac155`.
- Rollback R10: `sha256:3453f05f08dd4f8bb050c48b3e356a667dc9d15f161c326ff9d48efe102faf38`.

[YAML de bancada R12](https://raw.githubusercontent.com/andersonmarinm/jekitik/main/deploy/apps/jekitik-v46-r12-test.yaml). Instalação independente, IP e volume próprios; preservar R11. Portal HTTPS 443. DNS inicialmente desativado. Sem alteração automática de DHCP, firewall ou NAT. Catálogo principal R10 preservado até homologação e aceite. Nenhuma alteração física realizada nesta etapa.

Próxima revisão prevista: R13, prioridade à coleta real de tráfego WAN e ao ranking de consultas por aplicativo na Dashboard, sem valores simulados; demais pendências da R12 preservadas.
