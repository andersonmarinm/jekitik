# DNS R9 — fundação funcional (candidata, não homologada)

Coleta manual autenticada de `/ip/dns/cache/print` (REST: GET /rest/ip/dns/cache) através do transporte configurado, somente a propriedade name. Não ativa logging, não limpa cache, não modifica DNS, DHCP, NAT nem firewall. Cache contém nomes resolvidos pelo próprio roteador e por clientes; não é contagem de consultas, nem origem de clientes. Domínios podem estar ausentes devido a TTL, DNS externo, DoH/DoT/DoQ, VPN, cache dos clientes ou indisponibilidade. Nenhuma métrica de consultas ou bloqueios é inferida. Referência: https://manual.mikrotik.com/docs/network-management/dns/

A coleta exige confirmação administrativa. SQLite armazena até 30 amostras de até 10.000 nomes distintos e 2 MiB cada; expiração de sete dias executada na coleta e abertura do módulo (não é limpeza contínua enquanto o portal está parado). Exclusão de histórico disponível; backups antigos e páginas livres SQLite exigem política de retenção própria. O histórico contém nomes potencialmente sensíveis. Não enviar ao GitHub ou terceiros. Não atribui IP nem dispositivo.

Catálogo inicial curado localmente, classificação ASCII/punycode por limite de subdomínio e maior sufixo; não considera CDN genérica como aplicativo. Classificações são aproximações, não provas de uso. Ranking e rosca representam apenas domínios distintos no cache. Dados sem amostra ficam indisponíveis.

Políticas locais persistentes (até 1000): domínio exato, sufixo, aplicativo e categoria. Precedência determinística: qualquer permissão explícita correspondente vence bloqueios; sem regra, permite na simulação. Remover regra é reversão local; histórico de até 1000 alterações registra ator, regra anterior e decisão. Dry Run de um domínio lista decisão e correspondências; nenhuma regra é aplicada ao RouterOS. Não promete granularidade por cliente. Categorias sem catálogo são apenas rótulos.

## Próximas etapas
- Captura autorizada de eventos DNS reais, atribuição quando disponível, retenção configurável e expiração periódica.
- Resolvedor dedicado opt-in para granularidade por cliente/SSID/VLAN, com contingência independente. DNS Static/NXDOMAIN e Adlists são mecanismos globais do RouterOS, com impacto no cache e potencial de falsos positivos; não utilizar como filtro por dispositivo.
- Catálogo editável, listas externas licenciadas com limites e rollback, auditoria consultável, testes físicos e de carga.
- Aplicação real separada, aprovação, backup, objetos próprios e rollback; nunca interceptar TLS ou alterar DNS global automaticamente.

## Decisão de arquitetura R10

O resolvedor próprio deixa de ser apenas uma alternativa em avaliação e passa a ser requisito oficial do produto. Ver [DNS-SERVER-ARCHITECTURE.md](DNS-SERVER-ARCHITECTURE.md). A R9 ainda não escuta consultas DNS dos clientes nem aplica filtros reais.

## Implementação inicial R10

O servidor DNS próprio aplica regras antes do cache; precedência por maior CIDR entre regras aplicáveis e exceção no mesmo escopo, senão regras globais. Bloqueio de aliases em resposta e proteção contra DNSSEC falsificado. NXDOMAIN, REFUSED ou aviso HTTP. Consulte [R10-IMPLEMENTATION.md](R10-IMPLEMENTATION.md); cache RouterOS R9 continua separado. Ainda não há regras estáveis por identidade, grupos, agendas ou listas externas.

## R12 — precedência revisada (substitui regra de precedência anterior)

Maior CIDR aplicável; horário correspondente prevalece sobre estático no mesmo escopo; domínio exato > sufixo mais longo > aplicativo > categoria; allow vence empate. Sem regra de escopo, regras globais. Monitoramento não bloqueia. Ver [detalhes](DNS-POLICY-PRECEDENCE.md). Revisar regras R11 antes de migrar.

## R13

Políticas R12 mantidas. Dashboard mostra contagens reais; identidade persistente, perfis e listas externas ainda pendentes. Ver R13-PENDING-TASKS.md.

## R14

Fontes externas ampliam associação de categorias; uma categoria por fonte, múltiplas categorias por domínio possíveis. Mantida precedência R12, allow em empate. Ver DNS-CATEGORY-COVERAGE.md.
