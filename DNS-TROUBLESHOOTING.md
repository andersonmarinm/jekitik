# Diagnóstico — R12

Se portal não abrir, valide IP próprio, porta 443/TCP e certificado. Não há fallback automático; JEKITIK_LISTEN permite alternativa explícita 8443, com exposição YAML correspondente. Em Diagnóstico teste portas e permissões; se erro EACCES/EPERM verifique capability, não habilite privileged=yes. EADDRINUSE indica conflito no namespace, EADDRNOTAVAIL IP indisponível. REFUSED pode indicar ACL ou política; verifique IP de origem, modo, regra, RCODE e logs. Monitoramento não bloqueia. Teste UDP/TCP com endereço DNS do JekiTik, verifique resolução do upstream e histórico. Se browser continuar acessando, investigue cache, DoH, DNS alternativo, VPN, conexão existente, domínios compartilhados e endereços diretos. Não altere firewall automaticamente, não intercepte TLS. Preserve resolução de AD e contingência filtrante. Nenhum bloqueio confirmado somente por contagem do cache RouterOS.

## R13

Ausência de consultas no ranking não significa ausência de uso de internet: confira período, ACLs, DNS configurado nos clientes e descartes de eventos. Dados não são derivados do cache RouterOS.

## R14

Diagnóstico > Telemetria DNS distingue recebidas, ACL recusadas, upstream, cache, fila e SQLite. Teste ACL pelo IP real do cliente; teste DNS local não comprova origem externa. Confira cobertura das categorias e status das fontes. Não alterar firewall/DHCP automaticamente.
