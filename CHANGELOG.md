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

## V4.6 R11 — candidata corretiva DNS

- CAP_NET_BIND_SERVICE permitted no binário, bit efetivo somente durante bind; sem root permanente ou NAT.
- Configuração desejada persistente, última aplicada independente, erro original do kernel e retry.
- Diagnóstico de portas, capabilities, upstreams, estado e relatório; confirmação integrada.
- Linux restritivo: EACCES reproduzido e corrigido, UDP/TCP 53, HTTP 80 e restart aprovados. Ensaio físico e OCI pendentes.

R11: correção do smoke OCI após reinicialização — redescoberta da porta HTTPS efêmera, reautenticação, verificação explícita de persistência e listeners e logs de erro. Sem alterações no resolvedor ou requisitos de segurança.

## V4.6 R12 — núcleo de filtragem

- Portal HTTPS 443, bind com capability mínima; 8443 alternativa explícita.
- Monitoramento com decisões would_block; filtragem real por app, categoria, domínio, CIDR e horário semanal.
- Precedência revisada, teste de política, catálogo ampliado e contagens reais.
- Testes Linux restritivo, duas origens, atualização de regras e restart. Homologação física e escopo ampliado pendentes.

## V4.6 R13 — Dashboard funcional

- Coletor WAN compartilhado, seleção automática pela lista WAN ou manual, delta de contadores e histórico limitado.
- Controle de banda com múltiplas WANs independentes, nomes, operadoras e capacidade nominal.
- Ranking de consultas DNS por aplicativo/categoria/IP sobre período retido, indicadores reais e autoatualização.
- Preserva portas 443, 53 TCP/UDP e 80, filtragem R12 e proteções da PWA. Homologação física e escopo avançado pendentes.

## V4.6 R14 — candidata

- Bases iniciais adultas/apostas e importação HTTPS/hosts/texto, atualização, rollback, limites e índice de categorias.
- Filtro de conteúdo clean, toggles, cobertura, marcas SVG locais e indicadores compactos.
- Telemetria DNS/ACL, teste real local, histórico de origem local, página HTTP com app/categoria. WAN preservada. Homologação física pendente.

## V4.6 R15 — candidata

- Renomeia Controle de banda para Monitor de tráfego.
- Gráfico DNS por categoria centralizado, maior, legenda compacta abaixo e cores fixas.
- Detalhes quantitativos sob demanda, seleção por legenda ou gráfico, link para Filtro DNS.
- Motor DNS, histórico, políticas e monitoramento WAN preservados.

## V4.6 R16 — candidata

- Simplifica Interfaces monitoradas: nome, comentário, seleção; demais interfaces recolhidas por padrão em seção expansível.
- Preserva salvamento automático e descoberta de dispositivos.

## V1.0 Beta2 — V4.6 R17 candidata

- Central de atualização assistida, aviso de versão no menu, canais Stable e Beta e snapshot SQLite verificado.
- Atualização nativa RouterOS executada pelo administrador; sem ampliar privilégios de integração.
- Mantém funcionalidades R16 e tags anteriores.

- Changelog da revisão disponível abaixo do seletor Stable/Beta, com link ao commit exato e notas verificadas por canal.
\n## V1.0 Beta2.1 — R18\n\n- Atualizações abaixo de Configurações.\n- Logo IT Expert pequena centralizada entre traços no menu e no logon, adaptada aos temas.\n- Versão removida do rodapé lateral.\n- Compatibilidade de atualização com R17 preservada.\n
## V1.0 Beta2.1 — R19

- Assinatura IT Expert alinhada à esquerda no menu, sem traços.
- Removidos atalhos Diagnóstico e Perfil e administração do menu lateral; diagnóstico na Dashboard e saída no cabeçalho preservados.
- Sobre o JekiTik no final de Atualização.
- Logon preservado.

## V1.0 Beta2.1 — R20 candidata Beta

- Etapa de interfaces e primeira sincronização no assistente inicial.
- Estados claros de escopo vazio, coleta em andamento, falha, parcial e inventário vazio.
- Aproveitamento seguro de coleta parcial e preservação de dados históricos.
- Atualização periódica da Dashboard.

## V1.0 Beta2.1 — R21 candidata Beta

- Bloqueio por aplicativo no padrão visual do Filtro de conteúdo, com ícone, nome e interruptor.
- Detalhes, domínios, métricas e ranking recolhidos; permissões explícitas nas regras avançadas.
- Interruptor desligado remove apenas o bloqueio específico, sem anular outras políticas.

## V1.0 Beta2.1 — R22 candidata Beta

- Menu compacto com hexágono original e JTik: J azul, Tik roxo uniforme.
- Logo completa, logon e filtro de aplicativos R21 preservados.

## V1.0 Beta2.1 — R23 candidata Beta

- Botão Liberar em cada domínio do cache, com regra de domínio exato.
- Aba Log DNS com consultas reais permitidas, bloqueadas, que seriam bloqueadas e erros; busca por domínio/IP e paginação de 100 eventos.
- Ações Liberar/Bloquear no Log usam políticas existentes; não reescrevem eventos históricos.
