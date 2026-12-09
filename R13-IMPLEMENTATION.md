# JekiTik V4.6 R13 — Dashboard de telemetria real

Versão comercial V1.0 Beta1. Base exata da imagem R12 publicada: d3ee5a57021a2d17750102c6434617340164c451. Candidata, não homologada fisicamente. O catálogo principal não é promovido automaticamente.

## Entrega funcional
- Coletor WAN compartilhado no backend. Uma coleta por intervalo, independentemente da quantidade de sessões/navegadores. Intervalo padrão 5 s, configurável de 5 a 60 s; descoberta a cada minuto.
- Leitura de contadores rx-byte, tx-byte, rx-packet, tx-packet, estado, identificador e uptime. Fallback fixo somente leitura para print stats nos transportes API, SSH e REST. Leitura de /interface/list/member, /ip/dhcp-client, /interface/pppoe-client, /interface/vlan e /ip/address. API nativa segue padrão.
- Auto-seleção apenas de membros explícitos da lista WAN. DHCP e PPPoE são candidatos; interface estática sem lista exige confirmação manual. Até 16 WANs. Não presume ether1. Rejeita seleção sobreposta de pai e filho VLAN/PPPoE; topologia incompleta ou bridge/bond/túnel em conjunto múltiplo exige seleção alternativa. Topologias complexas além das relações descobertas precisam de revisão manual; não declara detecção universal de sobreposição.
- Diferenças de contadores divididas pelo tempo efetivo; amostras inválidas, interface inativa, reset, uptime regressivo, identificador alterado e lacunas grandes não geram tráfego fictício. Estado parcial não é apresentado como velocidade agregada completa.
- Amostras recentes em memória (até 1 h e 12000 pontos), consumo acumulado em buckets de 5 min (agregação de consulta em 1 h/4 h para períodos longos), flush periódico (~1 min), SQLite WAL, retenção 1–30 dias e limite 150 mil linhas. Dados observados, não consumo integral quando houver lacunas. Histórico separado por endereço/protocolo do roteador; troca de transporte pode abrir série distinta, e substituição por outro roteador no mesmo endereço exige revisão. Valores de intervalo atribuídos à janela de término; precisão histórica de 5 min. Desligamento abrupto pode perder até o lote ainda não persistido.
- Dashboard: download/upload verde/azul, gráficos de intervalos válidos, consumo observado, seleção de período e estado/última coleta. Controle de banda permite seleção manual, nome/operadora e capacidade nominal por WAN, gráficos recentes de até 5 min por link e utilização percentual. Não implementa QoS nem verifica disponibilidade externa da internet.
- Dashboard DNS usa agregações SQL sobre todo o período retido de dns_query_events, não cache RouterOS nem últimas 200 consultas. Ranking de aplicativos, rosca por categoria, totais, permitidas, bloqueadas, would_block (subconjunto de permitidas), erros, IPs, domínios, cache e latência. Top 20 IPs observados, sem associação MAC inventada. Filtros por período e decisão. Cobertura temporal real e contador de descartes.
- Ícones locais distintos e marcas tipográficas para aplicativos conhecidos, sem requisições externas; não são logotipos oficiais licenciados de todos os serviços.
- Atualização automática 5–15 s, sem requisições sobrepostas por componente, pausa em segundo plano, atualização manual e manutenção do último resultado na falha de uma API enquanto sessão válida. Proteção offline do portal/PWA mantida: tela privada fica indisponível se a conectividade da sessão falhar.

## Evidência física preliminar
Arthur GPT, leitura autenticada: RB5009 Munich executa app-jekitik-r12-test. DEV-01 conectou TCP 443, 53 e 80; consulta UDP/TCP 53 retornou REFUSED (RCODE 5) sem respostas A. Comprova listeners acessíveis, não autorização, resolução externa, página de aviso ou bloqueio real nos dois clientes físicos. Nenhuma alteração administrativa no roteador, DHCP, firewall ou containers. O conector administrativo disponível não possui consulta de contadores WAN homologada; não foi contornada a lista de comandos autorizados. Medição física R13 permanece pendente.

## Testes
Fixtures automatizadas: duas WANs independentes, interface LAN excluída, fallback stats, deltas com intervalo efetivo, proteção contra reset/reboot/lacuna/interface alterada, sobreposição de PPPoE com pai, persistência de histórico, GET não dispara nova consulta ao roteador. Agregação DNS de 350 eventos, com contagem permitida, bloqueada e would_block; filtro temporal e histórico retido. Teste REST de operação fixa e SSH de comando permitido. Regressão anterior preservada. Chrome verifica ranking com 250 registros de teste e navegação ao módulo WAN, além das verificações anteriores. Fixtures não são medições de produção.

## Limites e próximos passos
Não houve homologação física da R13; publicação depende de CI ARM64/AMD64 e conferência independente dos digests. Ver R13-PENDING-TASKS.md. Prioridade após publicação: medir contadores reais no Munich e validar DNS com clientes autorizados. Não promover catálogo até autorização.

## Verificação local final

56 testes/subtestes aprovados, zero falhas e um ignorado (TestManagedTLSModes sob root). go vet, go mod verify, build TypeScript/Vite e verificação de fontes OCI passaram. Chromium local confirmou os asserts da regressão de interface; um ensaio anterior falhou somente na remoção do perfil temporário, corrigida por encerramento gracioso sem relaxar os asserts. Linux em namespace restritivo confirmou UID/GID 65532, HTTPS 443, DNS UDP/TCP 53, HTTP 80, bloqueio e persistência após restart. CI e digests ainda não verificados nesta etapa. Base documental consultada: main 496da9f, preservadas evidências publicadas R11/R12.

## Publicação candidata R13 — 09/12/2026, 15:23 UTC

Imagem `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r13` publicada. [CI 48334572473](https://github.com/andersonmarinm/jekitik/actions/runs/48334572473): verify, ARM64, AMD64 e publish aprovados.

- Fonte exata: [dd451acd20ecdc5f4f169d0b6e1e4168fae989c3](https://github.com/andersonmarinm/jekitik/tree/dd451acd20ecdc5f4f169d0b6e1e4168fae989c3)
- Índice OCI: `sha256:6dfc5ff14b4403f738d2a77f50e952eae942cb4908188b788fb7e3e3ebd65e13`
- ARM64: `sha256:309e8c760efd97925a79066b121084049ff08bacf86c15b7edc87e28960634de`
- AMD64: `sha256:369dfd000eeb22ea61b9f1df297e816af365b685306a94f600195f3ad4c5a2c3`
- Conferência independente no GHCR: hashes dos manifests e configurações, commit de origem, UID/GID 65532 e portas 443 TCP, 53 TCP/UDP e 80 TCP verificados.
- Rollback R12: `sha256:7318b15a87abc8995f994342c365e8e7e12bf1ad4fd869b3c1df9adf535f0267`; R11 e R10 também conferidas e preservadas.

[YAML de bancada R13](https://raw.githubusercontent.com/andersonmarinm/jekitik/main/deploy/apps/jekitik-v46-r13-test.yaml). Instalação independente, IP e volume próprios; preservar R12. Portal HTTPS 443. DNS inicialmente desativado. Catálogo principal preservado até homologação física e autorização. Nenhuma alteração no Munich, DHCP, firewall ou rotas nesta etapa.

Próximos testes: confirmar interfaces WAN independentes, medir deltas de contadores reais e verificar gráficos/consumo observado; configurar DNS em dois clientes autorizados, verificar ranking e bloqueio. As pendências avançadas permanecem em R13-PENDING-TASKS.md.
