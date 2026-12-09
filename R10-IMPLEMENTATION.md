# JekiTik V4.6 R10 — primeira entrega do servidor DNS

Versão comercial V1.0 Beta1. Base: main b2462c9 (arquitetura oficial e R9). **Candidata de bancada; não homologada em RouterOS físico.** O catálogo operacional em main continua R9. Nenhuma mudança foi executada em DHCP, DNS, NAT ou firewall de equipamentos.

## Implementado
- Resolvedor encaminhador Go com github.com/miekg/dns v1.1.74, UDP/TCP, fallback TCP, EDNS0, cache positivo limitado a 512 entradas e TTL decrescente (máximo interno 300 s). Um endereço de escuta privado por instância; IPv4 e IPv6 aceitos pela configuração, transporte dual-stack simultâneo ainda não validado.
- Desativado por padrão; monitoramento sem bloqueio; filtragem ativa exige primeiro monitoramento. Configuração e auditoria persistentes em SQLite. Upstreams numéricos configurados explicitamente, sem fallback público automático; encaminhamento condicional de maior sufixo.
- Políticas globais R9 e por CIDR de origem, com precedência pelo CIDR mais específico entre regras correspondentes e permissão explícita dentro do escopo; depois regras globais. IP não é identidade persistente. Revalidação de políticas antes de respostas em cache, avaliação de aliases CNAME/DNAME/HTTPS/SVCB; conservador quanto a nomes adicionais. Sem encaminhar nomes já bloqueados.
- NXDOMAIN, REFUSED, aviso HTTP sinkhole A/AAAA conforme família do listener; outros tipos retornam NODATA no modo aviso. Não anuncia AD nem valida DNSSEC localmente. DoH/DoT upstream ainda pendentes.
- Serviço HTTP separado da administração, logo JekiTik, aviso HTML sanitizado, personalização de título/texto/organização/contato. HTTPS/HSTS podem impedir exibição. Sem interceptação TLS. Upload de logo, cores e endereço próprio HTTPS do aviso ainda pendentes.
- Eventos reais persistidos: horário, IP de origem, nome, tipo, aplicação/categoria aproximadas, decisão, política, RCODE, latência, cache. Até 20.000 eventos, 1–30 dias de retenção, exclusão com geração de fila e auditoria das configurações. Fila limitada com contador de descarte; métricas são do histórico retido, não de todas as consultas ao longo da vida. Ranking e rosca das últimas 200 consultas, filtros locais por texto e decisão; não mede visitas/banda.
- ACL privada explícita, limite agregado de 500 consultas/s, 32 operações simultâneas, conexões TCP/HTTP limitadas, timeouts e limite UDP 1232. Sem resolvedor público nem portas mapeadas no roteador. DNS e página escutam somente após configuração administrativa explícita; inventário independente.
- Assistente DHCPv4: leitura via transporte configurado, seleção de rede, prévia de script e rollback com precondições. Recusa DNS anterior indeterminado, opções personalizadas e rede fora da ACL. Não executa script. Requer IP estável, revisão e aprovação específica; sintaxe não validada em hardware.
- YAML universal de teste separado: 8443/tcp, 53/tcp, 53/udp, 80/tcp em expose, sem ports/NAT. Preserva web setup, descrição oficial, bootstrap, config-key, UID 65532 e volume.

## Evidências DEV-01
Go 1.26.11 obtido e validado por SHA-256 da distribuição oficial. Compilação TypeScript/Vite aprovada. go test -race -json ./...: 48 testes/subtestes aprovados, 0 falhas, 1 ignorado (TestManagedTLSModes, ambiente root; teste OCI cobre permissões de outro UID). Dois pacotes com testes aprovados; pacote de UI sem testes Go.
- TestResolverACLAndPolicy: ACL, encaminhamento condicional, bloqueio de categoria e alias.
- TestResolverWireAndNotice: UDP e TCP reais, monitoramento, bloqueio e aviso.
- TestResolverTwoSourcesHTTPAndEvents: duas origens loopback 127.0.0.1 e 127.0.0.3, resolver 127.0.0.2, upstream sintético 192.0.2.8; dois allow, dois block, um cache hit, uma consulta ao upstream; GET real HTTP 403 com domínio e aviso; persistência da configuração. Não são dois dispositivos físicos.
- TestResolverTCPFallback: upstream UDP truncado, fallback TCP e resposta AAAA.
- TestDHCPDNSPlan: prévia/rollback, recusa de DNS herdado e escopo não autorizado.
- CI inclui regressão do Chrome e smoke OCI das portas 53/80 sob UID padrão; publicação condicionada a todos os jobs. Digest deve ser conferido após publicação.

## Pendências explícitas
Homologação física RouterOS/Apps, bind 53/80 e IPv6 em RB5009, dois clientes físicos, DHCPv6/RDNSS, resolução e contingência AD real, autenticação AD, DNSSEC validante, DoT/DoH, saúde detalhada de upstream, correlação histórica inequívoca com inventário, grupos/perfis/SSID/VLAN/agendas, listas externas/licenças/SSRF, logos de aplicativos, exportação e relatórios completos, personalização avançada do aviso, failover/HA, performance e resiliência física, integração Arthur GPT além do inventário existente. A R9 permanece recuperação. Nenhum filtro de produção foi ativado.

## Procedimento de bancada
Instalar app independente após confirmar digest; IP privado estável. Criar administrador via HTTPS. DNS → Servidor DNS → Serviço: modo Monitoramento, ACL da rede isolada e upstream autorizado. Salvar. Em cliente de laboratório configure DNS manualmente e teste UDP/TCP. Consulte Consultas DNS. Escolha políticas globais ou por CIDR, resposta NXDOMAIN/REFUSED/aviso; confirme Filtragem ativa. Repita consultas com dois clientes. Para HTTP use domínio controlado de teste; HTTPS não deve ignorar TLS. Só então gere prévia DHCPv4 e rollback; aplicar com autorização e backup, nunca automaticamente. Se indisponível, restaurar DNS anterior do cliente/DHCP e renovar lease antes de desativar a instância.
