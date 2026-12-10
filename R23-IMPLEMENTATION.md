# V1.0 Beta2.1 — R23
Base R22 1bb59f73d881e6aadf08bf857abfb239d350858e.
- Liberar domínio do cache cria regra global de domínio exato, sem alteração de categoria ou subdomínios. Estado exibido é regra configurada, não resultado observado.
- GET /api/dns/log autenticado, paginação por ID (100 eventos), busca parametrizada por domínio/IP, filtros de decisão. Permitidos inclui would_block, identificado separadamente. Retenção existente de até 20 mil eventos; não confunde cache do RouterOS com consultas do JekiTik.
- Ações usam POST /api/dns/rules existente, confirmação em filtragem ativa, auditoria e atualização do resolvedor. Regras específicas por cliente/horário e aliases podem prevalecer. Histórico imutável em relação às alterações de política. Sem alteração de DHCP/NAT/firewall ou Munich.
- Candidata Beta; publicação condicionada à confirmação da R22 e CI. Stable R19 preservada.
