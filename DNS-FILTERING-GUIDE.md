# Guia de filtragem DNS — R12

Instale apenas candidata publicada e verificada, em IP próprio, volume próprio e sem substituir a produção. Acesso HTTPS sem :8443; verifique certificado. Configure inventário e servidor DNS. Em Serviço, modo Monitoramento, ACL de redes privadas de teste e upstreams explícitos IP:porta, sem loop. Em um cliente autorizado, configure manualmente apenas IP do JekiTik como DNS (IPv4/IPv6 conforme rede e servidor). Confirme UDP e TCP (dig @IP exemplo.org; dig +tcp @IP exemplo.org). Não altere DHCP de produção. Monitoramento não bloqueia. Verifique Consultas DNS e decisões seria bloqueada. Em Serviço selecione Filtragem ativa e salve. Em Aplicativos ou Filtro de conteúdo configure regras, confirmando alterações em modo ativo. Em Listas e políticas configure domínio/sufixo e exceções. Teste política por IP e horário (simulação não envia consulta). Para teste real de duas origens distintas:
- IP_A/32 | app | Instagram | block
- IP_A/32 | app | YouTube | allow
- IP_B/32 | app | Instagram | allow
- IP_B/32 | app | YouTube | block

Substitua IP_A/B por endereços reais autorizados. Insira uma regra por linha em Serviço, Políticas por IP/sub-rede. Use IPs estáveis. Não confundir com identidade permanente por MAC. Para horário: IP_A/32 | app | Instagram | block | 1,2,3,4,5 | 08:00 | 18:00. Domingo=0. DNS não encerra conexões estabelecidas nem garante bloqueio integral de aplicativos; caches, DoH/DoT, VPN, IP direto e domínios compartilhados limitam cobertura. Para HTTP aviso, escolha página de bloqueio; HTTPS/HSTS não pode exibir aviso universal sem interceptação, que não é suportada. Teste rollback e DNS corporativo antes de qualquer implantação DHCP.

## R13

Dashboard apresenta ranking SQL sobre histórico real retido. Clientes precisam consultar o resolvedor autorizado; monitoramento não bloqueia. IP observado não é identidade permanente.

## R14

Importe listas opcionais em Listas externas, verifique cobertura e ligue categorias no filtro compacto. Teste DNS local em Diagnóstico e valide clientes físicos separados. Base inicial não oferece cobertura ampla.
