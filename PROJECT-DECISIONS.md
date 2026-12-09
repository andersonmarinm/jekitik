# Decisões do projeto

## Aprovadas na V3.4

- Jekitik V1.0 Beta1, grafia visual JekiTik, gratuito e open source sob GNU GPLv3 (`GPL-3.0-only`).
- Repositório público `andersonmarinm/jekitik`, GHCR e distribuição ARM64 prioritária e AMD64 complementar.
- RB5009 com armazenamento externo já preparado pelo proprietário, sujeito à pré-verificação técnica.
- Aplicação mobile-first, pt-BR, fuso America/Sao_Paulo, temas claro, escuro e automático, logotipo original e seis módulos.
- Listas externas, incluindo catálogo StevenBlack quando revisado. Preparar `jekitik.yaml` e `apps.yaml` quando a configuração tiver sido validada no RouterOS.

## Implementado e verificável

A Fase 1 passou em testes locais em VM. O inventário da Fase 2 é somente leitura, com ID interno, registros persistentes e correções manuais. As imagens OCI da rodada anterior são mantidas com seus hashes. Uma distribuição atualizada deve apontar para a revisão de código correspondente.

## Pendências de validação

Benchmarks de carga progressiva, referência visual completa e configuração do catálogo Apps. O ensaio manual autorizado usa o digest ARM64 fixado, VETH e volumes dedicados e a bridge existente. O controle de acesso continua em simulação, com a integração REST de produção restrita a GET.

## V3.5

Repositório público andersonmarinm/jekitik em main. Tag experimental do GHCR 1.0.0-beta.1, mantendo V1.0 Beta1 no produto. A primeira etapa da Fase 3 é somente simulação local.

## Homologação V3.6

Usar o TAR nativo de plataforma para importação manual. Conservar as referências das revisões no GHCR. Montar arquivos de segredos no container e configurar apenas seus caminhos no RouterOS. Os testes de escrita da Fase 3 ficam em bancada isolada da integração de leitura em campo.

A V3.7 mantém a R2 como referência funcional. O ensaio de atualização exige aprovação do manifesto ARM64 e um backup consistente. Na janela, parar exclusivamente o Jekitik, copiar o diretório SQLite com seus arquivos auxiliares, executar backup SQLite e integrity_check na cópia, registrar soma e testar restauração isolada. Validar a migração aditiva em uma cópia antes de apontar a candidata ao volume. Preservar VETH, configuração, identidade, regras de proteção e seleção de interfaces. Em rollback, parar o processo e restaurar o conjunto consistente se a compatibilidade retroativa não estiver comprovada. Verificar a confiança TLS independentemente da versão restaurada.

A agenda é civil no fuso America/Sao_Paulo. Faixas terminam no instante final exclusivo; o dia selecionado é o dia de início quando a faixa cruza meia-noite. Uma exceção datada prevalece sobre a semana, e o bloqueio prevalece entre políticas de mesma prioridade. A configuração tem revisão otimista e histórico limitado a 100 versões; a interface lista as 20 mais recentes. A prévia é calculada para o dispositivo a partir do instante atual e não despacha operações. O adaptador de bancada limita cada nova entrada de bloqueio ao prazo restante de uma janela de cinco minutos; validar a expiração independente em RouterOS antes de uso físico.

## V3.9 R1

JEKITIK_TIMEZONE aceita o identificador IANA de fuso da agenda no processo; o padrão é America/Sao_Paulo. O portal exibe o fuso configurado.

## 09/12/2026 — Servidor DNS filtrante próprio

O JekiTik será resolvedor DNS utilizado diretamente pelos clientes, com encaminhamento upstream, políticas efetivas e página de bloqueio HTTP quando tecnicamente possível. Decisão oficial: [DNS-SERVER-ARCHITECTURE.md](DNS-SERVER-ARCHITECTURE.md). R9 mantém cache e simulação; R10 é a próxima etapa de implementação. Sem interceptação TLS nem alteração automática de redes.

## R10 — implementação inicial

Utilizar resolvedor encaminhador próprio integrado em Go, serviço inicialmente desativado, teste em monitoramento antes da filtragem. Políticas por CIDR são primeira granularidade, sem confundir com identidade persistente. DHCPv4 apenas prévia/rollback. Manter R9 no catálogo principal até decisão de promoção e preservar infraestrutura. Ver R10-IMPLEMENTATION.md.

## 09/12/2026 — revisão técnica atual R10

Publicação OCI confirmada; R10 promovida como revisão atual, mantendo V1.0 Beta1. R9 preservada para rollback. Homologação física pendente; serviço DNS inicialmente desativado. Ver R10-IMPLEMENTATION.md.

## R11 — portas padrão e privilégio mínimo

DNS 53/UDP e TCP, HTTP 80 e administração HTTPS 8443 mantidos. Resolver a abertura na imagem OCI, sem NAT obrigatório. Candidata com CAP_NET_BIND_SERVICE e diagnóstico; promover apenas após publicação, homologação e autorização.

## R12

Portal padrão 443 TCP, DNS 53 TCP/UDP, HTTP aviso 80. 8443 alternativa explícita; IP próprio do container, sem NAT obrigatório. Precedência por especificidade para permitir exceções e bloquear apps individuais. Modo monitor não bloqueia. Candidata, catálogo principal preservado até homologação e aceite.

## R13

Dashboard prioritária, apenas contadores e consultas reais. Auto WAN conservadora por lista explícita, seleção local e rejeição de sobreposição conhecida. Períodos observados, não estimar lacunas. Não vincular IP observado a identidade permanente. Preservar R12 e catálogo principal até aceite.

## R14

Categorias com cobertura vazia não simulam proteção; toggles compactos. Base inicial pequena e fontes opcionais explícitas; sem ativar regras na migração. Privilégio mínimo e portas preservados. Sem promoção automática.
