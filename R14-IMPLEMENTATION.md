# R14 — listas reais, interface compacta e telemetria DNS

Versão comercial V1.0 Beta1. Base R13 publicada dd451acd20ecdc5f4f169d0b6e1e4168fae989c3. Candidata, catálogo principal preservado.

## Evidências físicas R13
Munich RB5009, R13 no IP 192.168.190.197; DEV-01 10.30.35.48 temporariamente autorizado pelo administrador. 14 consultas UDP/TCP NOERROR e screenshot de 15 consultas permitidas. Após o administrador ativar filtragem de streaming, YouTube, Netflix e Prime Video retornaram o IP do JekiTik em UDP/TCP A; AAAA e HTTPS sem destino; HTTP 403 com aviso e domínio. Google/example.org permitidos. Spotify pertence a categoria distinta. Três consultas de conteúdo adulto receberam IP de documentação 203.0.113.250, não sinkhole JekiTik; o código R13 não tinha base adulta. Não atribuir bloqueio externo ao JekiTik. iPhone configurado com DNS manual, origem ainda não comprovada. Sem intervenção no firewall, DHCP ou containers.

## R14 implementada
- Base inicial pequena: 10 domínios adultos e 9 de apostas, subconjunto verificado das fontes GPL-3.0 HaGeZi. Não ativa políticas por padrão.
- Listas externas por categoria, até 8 fontes, importação manual/texto/arquivo hosts/URL HTTPS, edição, ativação, desativação, exclusão confirmada, atualização manual e periódica (1–168 h; 0 manual), consulta paginada e rollback de conteúdo. Presets NSFW e Gambling Mini, atualização sugerida 24 h. Downloads somente após configuração explícita. Sem redistribuir listas completas na imagem.
- Normalização, deduplicação, bloqueio de sufixo público, rejeição de formatos inválidos, proteção contra redução superior a 50% em fonte remota existente. Dois sufixos públicos descartados na fonte Gambling Mini; não ignorar corrupção geral. Até 150 mil registros por lista, 250 mil cadastrados, 8 MiB por entrada e 32 MiB de conteúdo/backup. Preserva última base válida em falha. Rollback restaura conteúdo anterior, não metadados antigos. Classificação por sufixo, bitmask de categorias, índice imutável em memória, substituição após transação SQLite; não consulta DB por domínio.
- Importador HTTPS sem proxy/redirecionamento/credenciais/query; porta 443 e hostname público, todos IPs resolvidos verificados, conexão fixada no IP verificado com validação TLS do hostname. Limite de tempo e tamanho. Não permite IP privado, loopback, link-local, CGNAT, documentação, IPv6 de transição/NAT64 conhecidos. DNS rebinding mitigado pelo pinning; ensaios de ataque controlado completos ainda pendentes.
- Catálogo interno continua a determinar aplicativo; listas podem associar várias categorias ao mesmo nome por fontes distintas. Precedência R12/R13 por escopo, horário e especificidade mantida, allow vence empate. Categoria vencedora aparece no histórico de bloqueios; demais eventos mostram classificação principal, não todos os rótulos. Não classifica retroativamente histórico.
- Filtro de conteúdo: linha com ícone, nome e toggle, detalhes separados; bloqueio configurado não significa filtragem ativa. Base inicial sinalizada; categoria vazia não pode ser ligada pelo toggle; regra já existente pode ser desligada. Regras avançadas permitem exceções e regras por categoria. Não confundir cobertura conhecida com proteção universal.
- Dashboard: 20 marcas SVG locais de Simple Icons 14.15.0, fallback para marcas não disponíveis; ícones e barras compactos, catálogo inicial claramente identificado quando não há consultas, sem repetir zeros de bloqueios, indicadores em três colunas, ausência de latência sem amostra. Sem CDN de ícones. Não afirma licença de cada marca; marcas identificam serviços, sem endosso.
- Telemetria: contadores de recepção, ACL, inválidas, upstream, cache, decisões, fila, gravação, erros, descartes e últimas datas desde a partida. Até 64 origens recusadas agregadas em memória sem domínio. ACL e política de conteúdo separadas. Teste de pertencimento ACL e consulta DNS local real UDP/TCP; histórico marca origem local, não comprova identidade de cliente externo. Não captura pacotes inválidos descartados antes do handler. Contadores de upstream referem-se a tentativas, não consultas únicas. Relatório sem credenciais.
- Página HTTP mantém 403, mostra categoria vencedora e aplicativo quando reconhecido. Personalização avançada logo/cor pendente. WAN R13 preservada.

## Homologação
Teste de software em loopback verificou conteúdo adulto, apostas, streaming, controles permitidos, listas carregadas sem restart, exceções, falha de atualização, persistência e ACL recusada. Testes reais de importação HTTPS executados no DEV-01: NSFW 103761 válidos; Gambling Mini 81195 válidos, 2 sufixos descartados. Não equivale a homologação física. Benchmarks e resultados de regressão abaixo. Ver R14-PENDING-TASKS.md.

## Resultado local final DEV-01
60 testes/subtestes aprovados (incluindo duas verificações opcionais com fontes reais), zero falhas, um ignorado TestManagedTLSModes sob root. CI offline ignora os dois testes opcionais de fontes reais; não mascara falhas. go vet, go mod verify, TypeScript/Vite, verificação OCI de fontes, Chromium em vários tamanhos de viewport aprovados. Regressores encontraram ausência de chave de cobertura zero, corrigida na API e UI; teste garante toggle Malware desabilitado. Linux restritivo reproduziu EACCES sem capability; com capability UID 65532, HTTPS 443, DNS UDP/TCP 53, HTTP 80, bloqueio e restart aprovados.

Benchmarks DEV-01 amd64 Intel i5-8500T, índice de sufixos (não latência DNS): 10k 86,14 ns/op; 50k 89,86 ns/op; 100k 96,18 ns/op; zero alocações por lookup. Construção e parsing: 13,46 ms/5,29 MB alocados cumulativamente (10k), 69,41 ms/23,83 MB (50k), 146,72 ms/47,67 MB (100k). Alocação cumulativa não equivale a RAM residente. Importação HTTPS real das duas fontes em ~0,55 s e ~0,51 s em teste anterior, sem representar desempenho do RB5009. Benchmarks de QPS, CPU e RSS físicos pendentes.

O CI ARM64/AMD64 e a publicação OCI ainda dependem do pipeline. Não promover catálogo antes de homologação e autorização. Fonte real pode variar ao longo do tempo; hashes das amostras locais em DNS-LIST-LICENSES.md.

## Publicação candidata R14 — 09/12/2026, 20:30 UTC

Imagem `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r14` publicada. [CI 48397296428](https://github.com/andersonmarinm/jekitik/actions/runs/48397296428): verify, ARM64, AMD64 e publish aprovados.

- Fonte exata: [0a45d6e894e41b4ca77c0119f50239e8d01713d7](https://github.com/andersonmarinm/jekitik/tree/0a45d6e894e41b4ca77c0119f50239e8d01713d7)
- Índice OCI: `sha256:3ccf34fbde4c91ff5de85d6fe42b1c27883d720205a95c954395983f0f915ac9`
- ARM64: `sha256:024ebf2021a778cd1077a6bff6e500fc0e873f5cda546f1dc01cfe8884766e14`
- AMD64: `sha256:c10b03fa49e92b1fb9323d016afc4617c2450bc3698774454472344bf3d05494`
- Conferência independente GHCR: hashes dos manifests por plataforma e configurações, commit de origem, UID/GID 65532 e portas 443 TCP, 53 TCP/UDP e 80 TCP verificados.
- Rollback R13: `sha256:6dfc5ff14b4403f738d2a77f50e952eae942cb4908188b788fb7e3e3ebd65e13` conferido.

[YAML de bancada R14](https://raw.githubusercontent.com/andersonmarinm/jekitik/main/deploy/apps/jekitik-v46-r14-test.yaml). Instalação independente, IP e volume próprios. DNS inicialmente desativado; importar fontes externas explicitamente. Catálogo principal preservado até homologação física e autorização. Nenhuma alteração no Munich, DHCP, firewall ou rotas nesta etapa.
