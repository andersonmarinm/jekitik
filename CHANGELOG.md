# Changelog

## V4.6 R9 — início da revisão técnica (não publicada)

- Branch criada a partir da R8 para evolução de identificação inteligente de dispositivos e módulo DNS.
- Matriz de implementação, requisitos de segurança e critérios de aceite documentados em [R9-IMPLEMENTATION.md](R9-IMPLEMENTATION.md).
- **Ainda não implementado/homologado nesta revisão:** novos coletores DNS, classificação inteligente por OUI, filtragem efetiva, testes físicos, imagem OCI R9 ou YAML instalável R9.
- Versão comercial preservada como JekiTik V1.0 Beta1.

## V4.6 R8 — API nativa como seleção inicial

- Assistente de conexão inicia com API nativa (TCP 8728) e geração de script. O aceite explícito de rede isolada continua obrigatório e desmarcado por padrão.
- SSH, API-SSL e REST HTTPS continuam disponíveis. Nenhum protocolo de instalações existentes é alterado automaticamente.
- YAML universal e descrição oficial preservados; imagem candidata independente da R7.

## V4.6 R7 — candidata multiprotocolo

- Conectores de leitura API nativa, API-SSL e SSH, com camada comum e REST preservado; quatro sessões simultâneas no máximo nos novos transportes.
- Assistente por protocolo, gateway/origem universais, porta editável, fingerprint SSH verificada, aceite de API sem TLS e descoberta limitada sem credenciais.
- Diagnóstico de leituras obrigatórias/opcionais, geração de scripts por protocolo, contas exclusivas, sem habilitar serviços ou alterar firewall/NAT.
- Configuração AES-GCM 0600, chave independente no Apps, migração R6 e rollback validado antes de reinício individual.
- Preservação do inventário CAPsMAN da R5/R6; regressão com 61 estações por quatro transportes em fixtures de protocolo.
- PWA: navegação network-first, revalidação de shell/worker; sem cache de API.
- Dockerfile inclui todos os Go de produção; CI verifica fontes e invariantes YAML. Sem mudança da versão comercial V1.0 Beta1.
- Homologação física, scripts reais e aceite em segundo roteador pendentes.

## V4.6 R6 — descoberta REST universal (candidata)

- YAML único sem hostname nem porta específicos de roteador. Recebe IP privado de rede e IP de origem por variáveis Apps.
- Descoberta limitada ao gateway privado nas portas 443, 8443, 9443 e 10443, sem credenciais, alterações no RouterOS ou DNS global. Exige TLS confiável e resposta de autenticação HTTP Basic do caminho REST. SAN de certificado é apenas candidato até validação TLS; não aceita CA desconhecida, wildcard ambíguo ou serviços múltiplos automaticamente.
- Fallback manual para portas diferentes, certificados privados, hostname ambíguo ou rede indisponível. Credenciais continuam obrigatórias e nenhum serviço é ativado automaticamente. Sugestões explícitas permanecem disponíveis para instalações geridas.
- Homologação física e publicação OCI pendentes; versão comercial V1.0 Beta1 mantida.

## V4.6 R5 — candidata de homologação

- Corrige descoberta Wi-Fi em interfaces dinâmicas CAPsMAN: resolve VLAN antes de aplicar o escopo monitorado; clientes registrados não dependem de DHCP/ARP. Preserva deduplicação por MAC e não amplia VLANs monitoradas.
- Oculta interfaces dinâmicas da configuração de monitoramento, mantendo a coleta auxiliar dos rádios. Impede novas seleções de interfaces dinâmicas na API, sem alterar configurações existentes.
- Diferencia clientes Wi-Fi do inventário total no dashboard.
- Teste de regressão com 61 clientes Wi-Fi (14 e 47 por SSID), VLAN não monitorada, VLAN ambígua e interfaces dinâmicas.
- Homologação física da candidata pendente; versão comercial permanece V1.0 Beta1.

## 8 de dezembro de 2026 · homologação física da V3.9 R1

- Atualização ARM64 da instalação de referência com backup restaurado em bancada e manutenção da imagem anterior para rollback.
- Validação dos ativos da PWA servidos pelo container, da integridade do inventário, da identidade HTTPS e do acesso REST de leitura.
- Medições físicas e roteiro de aceite no iPad registrados nesta rodada. A versão do produto continua Jekitik V1.0 Beta1.

## V1.0 Beta1 — em desenvolvimento

- Fundação do repositório, modelo de dados e trilha de homologação.
- Autenticação inicial, sessões, menu e temas.
- Diagnóstico de recursos RouterOS e configuração de build OCI multi-arquitetura.
- Logotipo fornecido pelo proprietário incorporado às telas de acesso e ao menu principal.
- Inventário somente de leitura com DHCP, ARP, IPv6, VLAN e Wi-Fi, cadastro persistente e identificação manual.
- Cartões, tabela, pesquisa, filtros e ficha individual de dispositivos.
- Ícones do símbolo JekiTik, manifesto PWA e marca adaptada ao tema.
- Preparação do repositório público e pipeline de verificação e publicação multiarch no GHCR.
- Atualização da toolchain para Go 1.26.11 após auditoria de vulnerabilidades.
- Imagens OCI ARM64 e AMD64 validadas em VM Docker, com volume persistente e HTTPS.
- Licença do código original documentada como GNU GPLv3 (`GPL-3.0-only`).
- Identidade persistente de dispositivos, primeira observação e SSIDs fornecidos pelo RouterOS.
- Planejamento de ensaio no RB5009 e integração futura pelo menu Apps.

## V3.5

Controle de acesso em Dry Run, com histórico, períodos rápidos, proteção por CIDR e prévia IPv4/IPv6. CI ajustado para Chrome no runner isolado. Tag experimental do GHCR 1.0.0-beta.1.

- Reconciliação e rollback em memória das listas IPv4 e IPv6 por dispositivo. A simulação conserva as conexões existentes e consulta a expiração ao ler a política.
- Diagnóstico REST compatível com resposta de recursos em objeto individual e em lista. Essas alterações são posteriores à imagem fixada para o ensaio.

## V3.6 · V1.0 Beta1

Configurações permite selecionar interfaces descobertas via REST e consultar VLAN, sub-redes e contagem de dispositivos. A seleção individual persiste em SQLite e substitui a preferência inicial definida no ambiente.

A revisão de homologação R2 foi publicada para ARM64 e AMD64 com SBOM SPDX. O ensaio físico confirmou HTTPS, descoberta em interfaces selecionadas, montagem de segredos, persistência de identificação na recriação e inicialização automática.

## Revisão técnica V3.7 R1

Correlação Wi-Fi por dispositivo, diagnóstico por ciclo de descoberta, proteção cadastrável por ID e CIDR, auditoria do Dry Run e geração opcional de identidade TLS em armazenamento privado. Inclui definições experimentais de MikroTik Apps. Produto Jekitik V1.0 Beta1 sob GPL-3.0-only.

- Instalação ARM64 da R1 em RB5009 com restauração de backup ensaiada e isolamento da chave gerenciada verificado dentro do container.

## Revisão técnica V3.8 R1

O diagnóstico discrimina falhas de transporte, TLS, DNS, timeout e status HTTP. A partida permite duas retentativas com espera crescente e conserva cada resultado. Horários permite simular perfis, grupos, faixas semanais e exceções temporárias com prévia de sete dias. O dashboard monitora a validade do certificado servido e disponibiliza seu certificado público.

## V3.9 R1

Dashboard de inventário, anel interativo, dispositivos recentes, navegação inferior, instalação PWA, cache estático versionado e fuso de horários configurável.

## V4.6 R9 — revisão técnica atual designada (V1.0 Beta1)

- Base OUI local MA-L/MA-M/MA-S e evidências, filtros de inventário e personalização de modelo/observações.
- DNS: coleta manual de cache, catálogo local, histórico limitado, políticas persistentes e simulação; nenhuma escrita no RouterOS.
- CI e smoke tests ARM64/AMD64 aprovados no commit 9d7a9df; publicação da revisão consolidada habilitada. Homologação física pendente; não há aplicação real de políticas DNS.

Publicação R9 confirmada: CI 48291491165, fonte 672993a1f306b8e3df990487078502151c778275, índice sha256:dcbee43398ebd995eb49fefb047b4baaf37af3e1200e69e9ff1bf98222f698c8. ARM64 e AMD64 conferidos diretamente no GHCR, inclusive o rótulo de revisão do código-fonte. Catálogo atualizado; R8 preservada; homologação física pendente.

## V4.6 R10 — primeira candidata DNS Server

- Resolvedor DNS real UDP/TCP, cache, encaminhamento condicional, monitoramento e filtragem explícita por regras globais/CIDR. Configuração e histórico persistentes; ACL e limites.
- NXDOMAIN, REFUSED e página HTTP de aviso separada, personalizada por texto. Sem interceptação TLS.
- Painel de consultas reais e ranking, prévia DHCPv4 com rollback sem escrita automática, YAML de bancada com portas internas 53 e 80.
- 48 testes/subtestes locais aprovados, um ignorado por execução root; publicação condicionada a CI e smoke OCI. Homologação física e funções avançadas pendentes, catálogo principal preservado.

## Publicação OCI verificada — 09/12/2026

- Imagem: `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r10`
- Índice: `sha256:3453f05f08dd4f8bb050c48b3e356a667dc9d15f161c326ff9d48efe102faf38`
- ARM64: `sha256:763712f0702091fb5e52cb9e3d68d7ff9cfb810cbe4c964badd5e1c9a9370d3f`
- AMD64: `sha256:1b4cb53222a453ef4c273d4651d16db6dce1518685f4c9b514b339f28881332d`
- Fonte: `039b5667e30e8041582deb18a8803d814ff7c8a4`; [CI aprovado](https://github.com/andersonmarinm/jekitik/actions/runs/48299214607).
- Conferência independente no GHCR: digests, revisão de origem, UID/GID 65532, portas 53 TCP/UDP, 80 TCP, 8443 TCP. R9 permanece disponível, índice `sha256:dcbee43398ebd995eb49fefb047b4baaf37af3e1200e69e9ff1bf98222f698c8`.
- Catálogo principal R10; auto-update desabilitado. DNS desativado inicialmente. Nenhum roteador alterado. Homologação física e funcionalidades avançadas permanecem pendentes.

## Publicação candidata R11 — 09/12/2026

A imagem `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r11` foi publicada. [CI 48311352503](https://github.com/andersonmarinm/jekitik/actions/runs/48311352503): verify, ARM64, AMD64 e publish aprovados. No smoke ARM64, o portal passou de localhost:32768 a localhost:32769 após restart; redescoberta e reautenticação passaram, com persistência e listeners ativos.

- Fonte exata: [b3e0e8080e77b36f3cd5ffdb031964577c3f7cfd](https://github.com/andersonmarinm/jekitik/tree/b3e0e8080e77b36f3cd5ffdb031964577c3f7cfd)
- Índice OCI: `sha256:33d271c3019f76a85635088fed3bf76fd52728114f6e06a5bdad8135a5cac155`
- ARM64: `sha256:cdb8fd95898c840dcb9f1ee5f2ee92eb30fa899baca9a54df8de53fa1f31e08e`
- AMD64: `sha256:657f9fc5125bf00f91054b6ef47925d9dcef4578f20bbfd57d03146345cca22f`
- Conferência independente no GHCR: digests, rótulo de revisão, UID/GID 65532 e portas padrão 53 TCP/UDP, 80 TCP e 8443 TCP confirmados. Testes OCI de capability aprovados; preservação pelo importador MikroTik ainda não comprovada.
- R10 permanece publicada e no catálogo principal; índice `sha256:3453f05f08dd4f8bb050c48b3e356a667dc9d15f161c326ff9d48efe102faf38`.

[YAML de bancada R11](https://raw.githubusercontent.com/andersonmarinm/jekitik/main/deploy/apps/jekitik-v46-r11-test.yaml). Instalação independente, volume e IP próprios; preserve R10. DNS inicialmente desativado. Não alterar DHCP, firewall ou NAT. Homologação física e promoção ao catálogo ainda pendentes. Nenhum roteador alterado.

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

## Publicação candidata R14 — 09/12/2026, 20:30 UTC

Imagem `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r14` publicada. [CI 48397296428](https://github.com/andersonmarinm/jekitik/actions/runs/48397296428): verify, ARM64, AMD64 e publish aprovados.

- Fonte exata: [0a45d6e894e41b4ca77c0119f50239e8d01713d7](https://github.com/andersonmarinm/jekitik/tree/0a45d6e894e41b4ca77c0119f50239e8d01713d7)
- Índice OCI: `sha256:3ccf34fbde4c91ff5de85d6fe42b1c27883d720205a95c954395983f0f915ac9`
- ARM64: `sha256:024ebf2021a778cd1077a6bff6e500fc0e873f5cda546f1dc01cfe8884766e14`
- AMD64: `sha256:c10b03fa49e92b1fb9323d016afc4617c2450bc3698774454472344bf3d05494`
- Conferência independente GHCR: hashes dos manifests por plataforma e configurações, commit de origem, UID/GID 65532 e portas 443 TCP, 53 TCP/UDP e 80 TCP verificados.
- Rollback R13: `sha256:6dfc5ff14b4403f738d2a77f50e952eae942cb4908188b788fb7e3e3ebd65e13` conferido.

[YAML de bancada R14](https://raw.githubusercontent.com/andersonmarinm/jekitik/main/deploy/apps/jekitik-v46-r14-test.yaml). Instalação independente, IP e volume próprios. DNS inicialmente desativado; importar fontes externas explicitamente. Catálogo principal preservado até homologação física e autorização. Nenhuma alteração no Munich, DHCP, firewall ou rotas nesta etapa.

## Publicação R15 para homologação

CI [48435234117](https://github.com/andersonmarinm/jekitik/actions/runs/48435234117) aprovado. Fonte exata: `a9ac129142c19325932e133db66bb5a499095b11`. Índice OCI: `sha256:36e54c9755150e914f7d9dc7e6dfe8ec53e8b92b11b58d53d549f25e079de814`; ARM64: `sha256:d82d46819fab010382db5a215825a8a21d0ed8f7615c2f9c2fae210165b1d830`; AMD64: `sha256:9b935677f53f012bb1702e1c417240b0d94b7f07f074bda29a80603559b4b534`. Conferência independente de hashes, commit, usuário 65532:65532 e portas 443/tcp, 53/tcp, 53/udp, 80/tcp aprovada. [YAML independente](https://raw.githubusercontent.com/andersonmarinm/jekitik/main/deploy/apps/jekitik-v46-r15-test.yaml). Catálogo principal preservado, instalação física pendente.

## Publicação R16 para homologação

CI [48444846042](https://github.com/andersonmarinm/jekitik/actions/runs/48444846042) aprovado. Fonte exata: `98c49e38398d26c3c91ecf25569ad418a91a8657`. Índice OCI: `sha256:1f268ecfef5f619ea2c9756d10ac9db8db39cd98fe3e9a992a526e7700d23a1c`; ARM64: `sha256:addc5cd2a124bf32a33c8fada8c47f73446b14adad39a9257c90e7e180a3adbe`; AMD64: `sha256:e3bebe50cb64285c98408fc949fb9d81372b321b29a7b8b39e529ba121266886`. Conferência independente de hashes, commit, usuário 65532:65532 e portas 443/tcp, 53/tcp, 53/udp, 80/tcp aprovada. [YAML independente](https://raw.githubusercontent.com/andersonmarinm/jekitik/main/deploy/apps/jekitik-v46-r16-test.yaml). Catálogo principal preservado, instalação física pendente.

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
