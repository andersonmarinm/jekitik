# JekiTik V4.6 R11 — correção DNS e diagnóstico

Versão comercial V1.0 Beta1. Base R10 consolidada bfefedb. Candidata, não homologada fisicamente. Catálogo principal permanece R10.

## Evidência da falha
Munich RB5009 RouterOS 7.26rc1, app-jekitik R10, UID/GID 65532, privileged=no, IP próprio 192.168.190.205. Portal HTTPS ativo; UDP 53 sem resposta, TCP 53 e 80 recusadas a partir do DEV-01. Tela R10 retornou "não foi possível abrir UDP DNS; confira IP e permissões". O erro original do kernel do Munich ainda não foi obtido. O resolvedor do roteador não demonstra conflito de sockets no namespace do container. Nenhuma configuração de rede alterada.

## Correção candidata
Executável OCI recebe somente cap_net_bind_service=p (permitted, sem bit effective) no estágio de build. Abertura de sockets usa thread bloqueada durante elevação temporária do bit efetivo, restabelecido imediatamente; se não estiver disponível, tenta bind normal e mostra errno real. Nenhum root permanente, privileged=yes, NAT, mudança de sysctl do roteador, porta alternativa operacional ou permissão ampla. Se o RouterOS descartar atributos estendidos ou limitar a capability, o processo pode não receber permissão e o diagnóstico deve evidenciar isso; não há garantia física. O bit permitted não exige capability efetiva no exec; o portal deve continuar disponível se o ambiente simplesmente remover a capability. Não promover antes do ensaio real.

## Evidências DEV-01
Namespace de rede isolado, ip_unprivileged_port_start=1024, UID/GID 65532, bounding set vazio no ensaio negativo. Sem capability: EACCES real para UDP/TCP 53 e TCP 80, bind em 1053/8080 aprovado; configuração desejada e erro persistidos. O primeiro ensaio com arquivo em /tmp (nosuid) também falhou; repetido em /var/tmp com xattr comprovado, bounding set apenas NET_BIND_SERVICE. CapEff=0 fora do bind, CapPrm=CapBnd=0x400. Com correção: UDP/TCP 53 resolver permitido, sinkhole de domínio bloqueado, HTTP 403 na porta 80, restart e filtragem persistida. Teste reproduzível em deploy/test-restricted-linux.py, executado somente em namespace de teste. Não confundir com ensaio ARM64 físico.
Teste R11DesiredSurvivesBindFailure: EADDRINUSE original, desejo preservado após reinicialização, retry após liberar porta, restauração, diagnóstico sem interromper serviço. Teste R11Errno diferencia EACCES, EPERM, EADDRINUSE, EADDRNOTAVAIL.
CI inclui Linux restritivo, Chrome e smoke OCI em duas arquiteturas com sysctl 1024 e bounding set somente NET_BIND_SERVICE; verifica capability, bind e restart. Publicação condicionada aos jobs.

## Persistência e operação
SQLite separa dns_service_desired (configuração desejada e tentativa) de dns_service_config (última aplicada). Configurações válidas são gravadas antes do bind. Erros de validação de entrada não são gravados como configuração aplicável. A falha não transforma modo desejado em desativado. O estado efetivo é independente. No boot restaura última aplicada, com retries limitados para IP temporariamente indisponível; uma configuração pendente que nunca funcionou exige tentativa explícita. Transição inicial para filtro requer monitoramento operacional. Se não houver solução segura, manter serviço não operacional e reportar erro. Nenhuma mudança automática de DHCP.

## Diagnóstico
Filtro DNS → Servidor DNS → Diagnóstico: UID/GID, CapEff/CapPrm/CapBnd/NoNewPrivs, limite de portas se disponível, endereços e IP de bind, modo desejado/aplicado, tentativa com errno, portas padrão e alternativas de diagnóstico, upstreams configurados, retry e cópia de relatório. Testes de portas liberam sockets imediatamente; listeners próprios ativos não são reabertos. Teste upstream usa consulta NS raiz apenas nos encaminhadores configurados explicitamente. Resposta da API administrativa indica portal acessível, não prova acesso externo. Relatório exclui credenciais. Confirmação de salvar integrada à UI; validação visual real iOS/PWA ainda pendente.

## Instalação de bancada
Usar deploy/apps/jekitik-v46-r11-test.yaml após comprovar CI e digest. Mantém UID 65532, descrição, web setup, portas 53 UDP/TCP, 80 TCP, 8443 TCP, placeholders, segredos e volume. Não substituir R10 até backup e aprovação. Não mudar DHCP, firewall ou RouterOS global. Configurar monitoramento, testar portas e copiar relatório. Testar DNS e página HTTP em clientes de laboratório. Se permission denied, capability ausente/ineficaz ou endereço inválido, não contornar com root/NAT; registrar evidência e manter R10. Confirmar origem, rollback e reinício. Homologação física via Arthur GPT depende de aprovação administrativa; não realizada nesta entrega.

## Correção do pipeline — execução 48309855729

Verify aprovado, inclusive Linux restritivo; builds das duas arquiteturas concluídos. O smoke OCI falhou ao consultar HTTPS após reinício, com conexão recusada na porta temporária 32768. A hipótese é reutilização do mapeamento efêmero anterior; o log não comprovou a causa exata. O teste agora redescobre a porta atual, aguarda a API, autentica novamente e exige que configuração aplicada, modo monitor e os três listeners estejam ativos. Diagnósticos de falha incluem estado do container e logs limitados, sem variáveis de ambiente. Fail-fast desativado para obter evidências independentes de ambas as arquiteturas. Nenhum requisito de capability ou threshold foi relaxado. Nova publicação somente se todos os testes passarem.

## Publicação candidata R11 — 09/12/2026

A imagem `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r11` foi publicada. [CI 48311352503](https://github.com/andersonmarinm/jekitik/actions/runs/48311352503): verify, ARM64, AMD64 e publish aprovados. No smoke ARM64, o portal passou de localhost:32768 a localhost:32769 após restart; redescoberta e reautenticação passaram, com persistência e listeners ativos.

- Fonte exata: [b3e0e8080e77b36f3cd5ffdb031964577c3f7cfd](https://github.com/andersonmarinm/jekitik/tree/b3e0e8080e77b36f3cd5ffdb031964577c3f7cfd)
- Índice OCI: `sha256:33d271c3019f76a85635088fed3bf76fd52728114f6e06a5bdad8135a5cac155`
- ARM64: `sha256:cdb8fd95898c840dcb9f1ee5f2ee92eb30fa899baca9a54df8de53fa1f31e08e`
- AMD64: `sha256:657f9fc5125bf00f91054b6ef47925d9dcef4578f20bbfd57d03146345cca22f`
- Conferência independente no GHCR: digests, rótulo de revisão, UID/GID 65532 e portas padrão 53 TCP/UDP, 80 TCP e 8443 TCP confirmados. Testes OCI de capability aprovados; preservação pelo importador MikroTik ainda não comprovada.
- R10 permanece publicada e no catálogo principal; índice `sha256:3453f05f08dd4f8bb050c48b3e356a667dc9d15f161c326ff9d48efe102faf38`.

[YAML de bancada R11](https://raw.githubusercontent.com/andersonmarinm/jekitik/main/deploy/apps/jekitik-v46-r11-test.yaml). Instalação independente, volume e IP próprios; preserve R10. DNS inicialmente desativado. Não alterar DHCP, firewall ou NAT. Homologação física e promoção ao catálogo ainda pendentes. Nenhum roteador alterado.
