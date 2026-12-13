# Checklist de homologação

## Instalação física da V3.9 R1 · 8 de dezembro de 2026

O RB5009 iniciou a imagem ARM64 do commit `4f95448` com inicialização automática. O manifesto ARM64 verificado foi `sha256:d4654dcf2ab04b13218a9f5ad5c6febb7133ec4c795515ca9d135a57d80d338c`. A cópia consistente do SQLite passou pelo teste de integridade, restauração, migração e reabertura pela versão anterior. A V3.7 R1 ficou disponível para retorno.

A conferência antes e depois incluiu todos os IDs, as correções manuais e a seleção de interfaces. Login, logout, diagnóstico REST de leitura, inventário, correlação Wi-Fi, ficha individual, modo simulado de acesso e leitura da agenda funcionaram. JavaScript, CSS, manifesto e service worker servidos pelo portal coincidiram byte a byte com o build da candidata. A identidade TLS persistiu com chave 0600, diretório 0700 e leitura restrita ao processo dedicado.

Em bancada isolada, a agenda recuperou perfil, associação, revisão, histórico e prévia após reinício do processo. A troca de fuso pela configuração do processo foi reconhecida. A suíte Go com detector de corrida passou, incluindo grupo, exceção temporária e virada do dia.

O Chrome no Mac capturou as telas da instalação por uma ponte local de leitura com validação do certificado na conexão HTTPS ao RB5009. As imagens e o banco ficam no ambiente privado. O aceite do Safari instalado no iPad e a decisão visual do proprietário estão em aberto.

| Plataforma | Arquitetura | Estado |
|---|---|---|
| MikroTik RB5009 | ARM64 | Instalação V3.9 R1 e inventário validados |
| Host Linux para desenvolvimento | AMD64 | Alvo complementar de build |
| Outros equipamentos e ARM32 | Variável | Avaliação futura |

- [ ] Registrar variante, CPU, RAM, armazenamento, versão, pacote e modo Container.
- [ ] Implantar OCI ARM64, VETH e volume externo EXT4 em bancada.
- [ ] Validar inicialização, persistência após recriação e restauração.
- [ ] Confirmar API HTTPS, redes gerenciadas, WANs e preservação de acesso administrativo.
- [ ] Validar IPv4, IPv6, VLANs, múltiplas WANs, DNS, políticas, filas e FastTrack.
- [ ] Simular reinícios, perda de armazenamento, queda do DNS e atualização de listas.
- [ ] Validar interface móvel, PWA, segurança, backup, rollback e desinstalação.
- [ ] Registrar medições conforme RB5009-BENCHMARK.md.

## Evidência de desenvolvimento

- [x] Build TypeScript/Vite com marca e ícones estáticos.
- [x] Testes Go de instalação, login, sessões, logout, controle de origem, persistência SQLite e simulação REST HTTPS.
- [x] Certificado TLS RouterOS desconhecido recusado e CA de teste aceita.
- [x] Inventário sintético com escopo por interface, correlação por MAC, OUI, coleta parcial, marcação offline e edição local.
- [x] Chrome desktop e viewport móvel de 390 px. Ver [capturas com dados sintéticos](docs/evidence/README.md).
- [x] Auditoria Gitleaks do checkout e histórico alcançável. Zero alertas e zero commits.
- [ ] Validar com as referências visuais aprovadas e executar a matriz completa de navegadores.
- [ ] Instalar e medir em RB5009 físico.

O repositório ainda é local. O código-fonte está licenciado sob GPL-3.0-only. Não há release homologada nem pacote público.

## Execução local das imagens

- [x] Build OCI ARM64 e AMD64 usando Docker 29.5.2 em uma VM Colima ARM64.
- [x] Inicialização HTTPS, primeiro acesso, inventário protegido e autenticação após recriação do container com o mesmo volume em ambas as arquiteturas.
- [x] Exportação e verificação da estrutura OCI dos dois TARs locais.
- [ ] Execução em host AMD64 nativo. O teste AMD64 local utilizou tradução na VM ARM64.
- [ ] Importação do TAR pelo RouterOS, persistência em USB e comparação de desempenho no RB5009.

| Plataforma | Tamanho local da imagem | TAR OCI | Amostra de memória | CPU na amostra |
|---|---:|---:|---:|---:|
| linux/arm64 | 5.903.025 bytes | 5.918.720 bytes | 2,344 MiB | 0,00% |
| linux/amd64 | 6.269.144 bytes | 6.285.312 bytes | 42,2 MiB | 0,00% |

Amostra obtida com `docker stats --no-stream` em instalação vazia, após autenticação e leitura do inventário. A medição AMD64 inclui os efeitos do ambiente de tradução. Esses números são de bancada virtual e não representam consumo em carga nem homologação.

| Arquivo local | SHA-256 |
|---|---|
| artifacts/jekitik-arm64.tar | `c5a024a29c9ac73a0c043095c93de5fbf1e480c1ea023a5a3ccbc6b587184f95` |
| artifacts/jekitik-amd64.tar | `3f6fea926d4a98c15a2164461ac383b392527914d38fbd5d4a4dbc59aee292fb` |

A auditoria npm encontrou zero alertas. Após atualizar Go para 1.26.11, o govulncheck apontou zero vulnerabilidades alcançáveis. O único alerta indireto identificado é específico de Windows em uma função não usada.

## Revalidação V3.4

- [x] Commit de código `7ae3121b1e46ad2c447541302ba6485af2b84d3e`, GNU GPLv3 (`GPL-3.0-only`).
- [x] Build React, `go vet`, `go test -race` e Govulncheck. Zero vulnerabilidades alcançáveis neste scan. O alerta indireto Windows permanece fora dos alvos Linux.
- [x] Testes de migração SQLite, IDs persistentes, primeira observação, SSID, deduplicação, endereços IPv4/IPv6, falha e recuperação do RouterOS simulado.
- [x] Chrome desktop e móvel com dados sintéticos.
- [x] Gitleaks sem alertas no checkout, staged e no primeiro commit.
- [x] Novas imagens locais com licença, testadas em HTTPS e recriação do container.
- [ ] CI remoto e publicação GHCR.
- [ ] Importação no RouterOS e medições físicas.

Os TARs da rodada anterior foram preservados com os mesmos SHA-256. As novas imagens incluem a licença no container e o rótulo OCI da revisão de código.

| Imagem V3.4 | Bytes do TAR | RAM | CPU |
|---|---:|---:|---:|
| ARM64 | 5.932.032 | 2,398 MiB | 0,00% |
| AMD64 | 6.298.112 | 42,3 MiB | 0,00% |

Amostras de inventário vazio na VM Colima. AMD64 foi executada em tradução no host ARM64.

| Arquivo | SHA-256 do TAR | Digest OCI local |
|---|---|---|
| artifacts/jekitik-v34-arm64.tar | `2d57ec9bd7197eab019e28ff00b75fb6763037a0725f23781b44e08d1d4cbc58` | `sha256:2e78262aff4529c6c4614d42602c0fb281933387528478d5c2bd705cb17a92c3` |
| artifacts/jekitik-v34-amd64.tar | `0f0b7f06ac94cd13267334ef3312099d2eb64d0031c0b9da63661680d32bde6c` | `sha256:6dcec3b2eaad1c5fa6531abe82c76c02b7d5049339964ad49881bfcf9f453d1f` |

## V3.5

O código está publicado em [andersonmarinm/jekitik](https://github.com/andersonmarinm/jekitik), branch main, com licença reconhecida pelo GitHub. O primeiro CI sinalizou timeout na inicialização do Chrome. O teste foi ajustado para o runner isolado. Os TARs anteriores foram preservados.

### Resultado do CI e distribuição

O [workflow V3.5](https://github.com/andersonmarinm/jekitik/actions/runs/48096970614) passou em verificação, smoke tests ARM64 e AMD64 em runners nativos e envio ao GHCR. O código compilado corresponde ao commit `0475fc8ce6be97186277274e308e010c4e04d1c2`. O download anônimo verificou todas as camadas de ambas as plataformas e a presença de SBOM SPDX e metadados de GPL-3.0-only.

| Referência | Digest OCI |
|---|---|
| `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1` | `sha256:7f736c3be4b81695a0894a125f0c1523f74b4cc5d31d3851c7404299b8a0e59d` |
| Manifest ARM64 | `sha256:15aa463724a86766bae8c490159ff90953fe1ab0be9b984dd7e1a5dedb07a3be` |
| Manifest AMD64 | `sha256:210cccc5dad9a5f1f9738e99c6bf62c4bba84c8958d87789f563a2e27dd408d3` |

A pré-verificação física somente leitura foi concluída e o plano está em documento privado. A instalação manual foi autorizada. O índice e as camadas ARM64 foram verificados novamente. O TAR de transferência tem SHA-256 `0de109c03dea6f99cf716b7f2e0a315801ec9a8afbdc70ee89ad02bf72074293`.

A pré-verificação identificou uma incompatibilidade no diagnóstico da imagem aprovada. O endpoint de recursos pode retornar um objeto JSON individual. A correção no código aceita esse formato e o formato em lista. O digest citado acima corresponde à revisão anterior à correção.

A homologação física do portal exige registrar primeiro acesso, login, inventário por fonte, visualizações desktop e mobile, persistência após reinício e recriação e estabilidade dos serviços vizinhos. As capturas reais ficam sob guarda privada do operador.

## V3.6 · primeiro boot físico

A imagem do commit `72855fe` iniciou em um RB5009 ARM64 com RouterOS 7.26rc1. O cliente validou o certificado dedicado do portal e recebeu a resposta de sessão em HTTPS. O importador aceitou o TAR nativo de `docker save` obtido após pull do digest ARM64. Um arquivo montado manualmente em formato legado foi rejeitado na verificação das camadas.

Um ensaio com valor fictício confirmou que o registro de alterações do RouterOS pode conter valores de `/container/envs`. A revisão R2 aceita arquivos para a senha de leitura e o token de primeiro acesso. O índice multiarch e os SBOM SPDX 2.3 de ambas as plataformas foram verificados após publicação.

| Imagem Beta1 | Commit | ARM64 |
|---|---|---|
| `1.0.0-beta.1-v3.6` | `72855fe` | `sha256:27082bc6127d85a1efe687f2a430409554401dfa61f23bf7ddf0fa42f6d6fd57` |
| `1.0.0-beta.1-v3.6-r2` | `730b011` | `sha256:764e839f9783a0ef5723372e3a703c11adcfaa3035c5a32403863c8739a4169e` |

[CI e publicação da R2](https://github.com/andersonmarinm/jekitik/actions/runs/48104019286)

### Homologação da revisão R2

O RB5009 executou o manifesto ARM64 da revisão R2. O importador aceitou o TAR produzido por `docker save` a partir do manifesto de plataforma. A aplicação leu o token e a senha de integração de arquivos em montagem somente leitura. O TLS do portal foi validado pelo endereço do certificado e o diagnóstico do roteador passou com a conta dedicada de leitura.

No build 7.26rc1 ensaiado, o argumento `hosts=nome:IPv4` gerou a entrada correta em `/etc/hosts`. Conferir o arquivo e o destino da conexão no equipamento alvo antes da homologação. A aplicação preservou a conta, o ID de dispositivo e a correção manual após reinício e recriação com o mesmo volume. A correção temporária foi desfeita e o autostart habilitado.

O ensaio registrou primeiro acesso, login, dashboard, cartões, tabela, pesquisa, ficha individual e viewport móvel no Chrome. As capturas com dados reais e as contagens por origem ficam em relatório privado. Registros de rádio cujo nome de interface está fora da seleção ficam excluídos da coleta, mesmo que o dispositivo seja conhecido por uma VLAN.

## V3.7 R1

A homologação da R2 permanece como referência de execução física. A candidata adiciona testes de permissões por UID em containers de bancada, correlação de rádio, métricas por ciclo e persistência de operações. O procedimento de aceite exige autorização da imagem, backup e verificação de propriedade e acesso à chave dentro do namespace Linux. Os registros reais de topologia e resultados particulares ficam no relatório privado.

O [workflow de publicação da V3.7 R1](https://github.com/andersonmarinm/jekitik/actions/runs/48110678250) passou no commit `889a0d347a95b1a7d59a81fd2b1d4d13ad50f5aa`. Uma verificação independente por pull anônimo conferiu os hashes das camadas, os metadados de licença e versão e a associação de cada SBOM SPDX 2.3 ao respectivo manifesto.

| Artefato de 1.0.0-beta.1-v3.7-r1 | Digest SHA-256 | Camadas comprimidas |
|---|---|---:|
| Índice | `d95916b57316e108137b42f87ec95bf7c8aff8cef5b2aa86883fc97b59c710c1` | — |
| Linux ARM64 | `73f779417ea17f427935df33ec3a36cb563e3e1ef7bc2d5d2fc2cf18e277e123` | 6.476.513 bytes |
| Linux AMD64 | `781afe39011a5ba7c07ae9935afeb82147d9605db2b284bc50dc8fe446f9c5d1` | 6.856.796 bytes |

A candidata executada em um cliente externo completou três ciclos de inventário por REST HTTPS com validação TLS em equipamento físico. A bancada Chrome verificou também o histórico de rádio, o diagnóstico e o cadastro e remoção de proteção. A medição do encaminhamento com FastTrack segue pendente.

O ensaio físico autorizado importou a R1 ARM64, comprovou a restauração do backup e a compatibilidade do esquema com a R2. A primeira importação com uma cópia SQLite enviada por SFTP encontrou erro de escrita; o retorno à R2 restaurou o portal. A instalação no volume original passou na validação TLS com UID distinto. Login, associação Wi-Fi, seleção de interfaces e telas de inventário passaram na imagem física. Após recriação, uma coleta falhou durante a partida; o ciclo seguinte completou todas as fontes, preservando o ID, o histórico e a configuração. O autostart ficou habilitado e a R2 permaneceu parada como reserva funcional.

## V3.8 R1

Os testes de software exercitam falha e recuperação do inventário, banco persistente, agenda semanal, conflitos, limites de tempo e isolamento do adaptador. A janela de partida da V3.7 mostrou falhas simultâneas em todos os endpoints; os registros dessa imagem não distinguem a causa. A comprovação de FastTrack, expiração no equipamento, conexões estabelecidas e throughput depende de encaminhamento real em bancada isolada. O próximo upgrade físico exige aprovação específica do novo manifesto, backup consistente, validação da migração em cópia e preservação da identidade TLS. No aceite, conferir login, seleção de interfaces, ID estável, permissões da chave e sequência de ciclos. Restaurar o volume consistente e a revisão anterior se necessário.

Imagem pública `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v3.8-r1` do commit `d06e8525d85436eb31e34df38852001692405087`. Testes, builds nativos, verificações de segurança e publicação passaram no [GitHub Actions](https://github.com/andersonmarinm/jekitik/actions/runs/48134084025). Um pull anônimo independente validou as camadas e a referência do SBOM SPDX 2.3 para cada plataforma.

| Artefato | Digest | Bytes comprimidos das camadas |
|---|---|---:|
| Índice | `sha256:ec4a512598085eca3f725ad303fdba6f7c29486d0e29af22060f40b21ba4f6d9` | — |
| arm64 | `sha256:8d22f918c6d4e04d6d7e551d85488b1f73c44d6f686bc41333f85ec8994d937e` | 6503849 |
| amd64 | `sha256:c9497bfa8ca6a08dccc7bdbd53588c5f36d522e35027a044dd27eb61782eecf8` | 6885890 |

## V3.9 R1

A avaliação V3.9 distingue capturas sintéticas em Chrome, aprovação visual pelo proprietário e testes físicos futuros. [Matriz mobile](MOBILE-HOMOLOGATION.md).

Imagem `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v3.9-r1`, commit `4f95448da8a2f64ebeadc0487155cd0a6a6874f7`. Build e testes publicados no [GitHub Actions](https://github.com/andersonmarinm/jekitik/actions/runs/48137215183). Camadas e SBOM SPDX 2.3 conferidos por download anônimo.

| Artefato | Digest | Bytes comprimidos |
|---|---|---:|
| Índice | `sha256:ed42e474e5cf6decd6c181f1b57495035a4e505ff46e86bd6cfbcb73ee1d006d` | — |
| arm64 | `sha256:d4654dcf2ab04b13218a9f5ad5c6febb7133ec4c795515ca9d135a57d80d338c` | 6657109 |
| amd64 | `sha256:32007c2f1e81496408349961a820a0daacd24fd84ac5e191450e0384bb12af08` | 7038116 |

## V4.6 R10 — laboratório de software

No DEV-01, Go 1.26.11, 48 testes/subtestes passaram com race detector, um ignorado em root. Ensaios reais UDP/TCP, fallback TCP, duas origens loopback com decisões distintas, evento SQLite e HTTP 403 de aviso aprovado. Não constitui homologação física; nenhum DHCP ou roteador modificado. CI valida também Chrome e OCI. Ver R10-IMPLEMENTATION.md.

## Publicação OCI verificada — 09/12/2026

- Imagem: `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r10`
- Índice: `sha256:3453f05f08dd4f8bb050c48b3e356a667dc9d15f161c326ff9d48efe102faf38`
- ARM64: `sha256:763712f0702091fb5e52cb9e3d68d7ff9cfb810cbe4c964badd5e1c9a9370d3f`
- AMD64: `sha256:1b4cb53222a453ef4c273d4651d16db6dce1518685f4c9b514b339f28881332d`
- Fonte: `039b5667e30e8041582deb18a8803d814ff7c8a4`; [CI aprovado](https://github.com/andersonmarinm/jekitik/actions/runs/48299214607).
- Conferência independente no GHCR: digests, revisão de origem, UID/GID 65532, portas 53 TCP/UDP, 80 TCP, 8443 TCP. R9 permanece disponível, índice `sha256:dcbee43398ebd995eb49fefb047b4baaf37af3e1200e69e9ff1bf98222f698c8`.
- Catálogo principal R10; auto-update desabilitado. DNS desativado inicialmente. Nenhum roteador alterado. Homologação física e funcionalidades avançadas permanecem pendentes.

## R11 publicada para homologação

A candidata corretiva R11 está publicada nas duas arquiteturas. O catálogo principal continua R10, conforme critério de homologação física. [YAML independente](deploy/apps/jekitik-v46-r11-test.yaml) · [Evidências, diagnóstico e digests](R11-IMPLEMENTATION.md). A R11 mantém as portas padrão e o UID/GID 65532; teste de capability no RouterOS permanece pendente. Não alterar DHCP até validar resolução e recuperação.

## R12 publicada para homologação

A candidata R12 com HTTPS 443 e filtragem DNS foi publicada nas duas arquiteturas. Catálogo principal permanece R10 até aceite físico. [YAML independente](deploy/apps/jekitik-v46-r12-test.yaml) · [Evidências, digests e pendências](R12-IMPLEMENTATION.md) · [Guia de filtragem](DNS-FILTERING-GUIDE.md). Preserve R11 e não altere DHCP antes de validar clientes de laboratório. Próxima revisão R13: tráfego WAN real e consultas por aplicativo na Dashboard.

## R13 publicada para homologação

A candidata R13 com Dashboard WAN e ranking DNS real foi publicada para ARM64 e AMD64. [YAML independente](deploy/apps/jekitik-v46-r13-test.yaml) · [Evidências e digests](R13-IMPLEMENTATION.md) · [Pendências](R13-PENDING-TASKS.md). Catálogo principal preservado até homologação e autorização. Preserve R12; teste WAN e DNS com clientes autorizados antes de alterar DHCP.

## R14 publicada para homologação

Candidata R14 com listas DNS externas, toggles e telemetria publicada para ARM64 e AMD64. [YAML independente](deploy/apps/jekitik-v46-r14-test.yaml) · [Evidências e digests](R14-IMPLEMENTATION.md) · [Pendências](R14-PENDING-TASKS.md). Catálogo principal preservado até homologação e autorização. Preserve R13; importe listas explicitamente e teste com clientes autorizados antes de alterar DHCP. Código-fonte exato na branch release/v4.6-r14; a main disponibiliza documentação e YAML de bancada, não é promoção do código.

## R15 e R16 publicadas para homologação

R15: Monitor de tráfego, gráfico centralizado e legenda clean. R16: interfaces monitoradas no topo, nome/comentário e demais recolhidas. [YAML R16](deploy/apps/jekitik-v46-r16-test.yaml) · [YAML R15](deploy/apps/jekitik-v46-r15-test.yaml) · [Evidências R16](R16-IMPLEMENTATION.md) · [Evidências R15](R15-IMPLEMENTATION.md). Ambas as arquiteturas conferidas. Instalações independentes com IP e volume próprios; catálogo principal preservado até autorização. A main disponibiliza documentação e YAMLs, sem promoção do código.

## V1.0 Beta2 — V4.6 R17 publicada para homologação

Publicada em 09/12/2026 22:43:57 BRT (10/12/2026 01:43:57 UTC). [CI 48449972277](https://github.com/andersonmarinm/jekitik/actions/runs/48449972277): verify, ARM64, AMD64 e publish aprovados. Fonte exata: `4e4133ee0fb8878d68e362dce09fe7eadf83881e`. Índice OCI verificado: `sha256:7aae16163d4f7d8648e06ff7b03613700bc762ffb845a66e87d9e9b27fcb7ac5`. Tags imutável R17, stable e beta apontam para o mesmo digest inicial. Verificação independente das duas arquiteturas, hashes, labels, UID/GID e portas concluída. Os manifestos [Stable](deploy/updates/stable.json) e [Beta](deploy/updates/beta.json) contêm notas reais da revisão. Próximas versões Beta não devem mover Stable sem aceite explícito. O canal Stable inicial não equivale a homologação física ou versão final. YAMLs independentes: [Stable](deploy/apps/jekitik-stable.yaml), [Beta](deploy/apps/jekitik-beta.yaml) e [R17 bancada](deploy/apps/jekitik-v46-r17-test.yaml). Use um canal por instalação, sem compartilhar volume entre instâncias. Catálogo principal preservado. Atualização assistida, não execução automática. Homologação física e migração/rollback ainda pendentes. Nenhuma configuração do Munich foi alterada.

## V1.0 Beta2.1 — V4.6 R18

Publicação nos canais Stable e Beta. Menu e logon com assinatura IT Expert; Atualizações abaixo de Configurações. Fonte: 4f6c21a014d29c8cd242564d0257e37a158ad362. OCI: sha256:e2660a7322ea863ec47aa38740aae3754bb3f49e11d0f3cf1bc4ab64da6eca05. YAMLs Stable/Beta e manifestos conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta2.1 — V4.6 R19

Publicação nos canais Stable e Beta, autorizada pelo administrador. Menu simplificado, Sobre o JekiTik em Atualização, logon preservado. Fonte: 727c81c16a59892400711030266ff0232877c317. OCI: sha256:0174ab534320016af91263bf6bfc3fd3bce8e09a87a1e8600d80827beb0d816a. YAMLs e manifestos conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta2.1 — V4.6 R20

Publicação exclusivamente Beta. Assistente de inventário, estados da Dashboard e coleta parcial segura. Stable R19 preservada. Fonte: 0c756074479539c8f9a20f69a133e7bb6f154942. OCI: sha256:d48e95417502b61b477b8a2ce7e1a54d64975c2439d358a4766ca4b7470436b5. YAML e manifesto Beta conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta2.1 — V4.6 R21

Publicação exclusivamente Beta. Bloqueio por aplicativo simplificado; detalhes recolhidos. Stable R19 preservada. Fonte: 1fca07a3f8d79390cb6736b072897435cf82a071. OCI: sha256:457469114ec17c70e84fb1897503ee264b6b55a578d73a7d850074456d6088c9. YAML e manifesto Beta conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta2.1 — V4.6 R22

Publicação exclusivamente Beta. Marca compacta JTik; filtro de aplicativos R21 preservado. Stable R19 preservada. Fonte: 1bb59f73d881e6aadf08bf857abfb239d350858e. OCI: sha256:61d55b4772231d45d9d0efd656ecdfc29a1fa7212617c100eb230700aa467134. YAML e manifesto Beta conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta2.1 — V4.6 R23

Publicação exclusivamente Beta. Liberação por domínio e Log DNS com ações diretas. Stable R19 preservada. Fonte: e6176fd35883937ba7253d331d54aa3afc7f9fb3. OCI: sha256:88e8dfe0e9ba4606e0afe0326ffe7ad67cf269f70e874c4743c8cd6ee32ddf0d. YAML e manifesto Beta conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta3 — V4.6 R24

Publicação exclusivamente Beta. Internacionalização e interface refinada; contrato de atualização compatível com R23. Stable R19 preservada. Fonte: 8e01148a3e0178cf186ff442c37d0f005fbbdc0f. OCI: sha256:f49d7aeb8c5db64fa3cd603d3363ad5edbd48eba37f5c61ab1d9a59251ef6413. YAML e manifesto Beta conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta3 — V4.6 R25

Publicação exclusivamente Beta. Correções DNS e interface; contrato de atualização compatível com R24. Stable R19 preservada. Fonte: 27fcc007e7b5518ec47e20001de97b3c17a83d2a. OCI: sha256:34337f9909821c618a479db476b73e8df0f777bca58680304db4924ee9aaadc1. YAML e manifesto Beta conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.
