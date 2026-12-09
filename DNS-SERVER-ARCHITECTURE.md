# JekiTik DNS Server — definição oficial de arquitetura

**Decisão de 09/12/2026:** o JekiTik é também um servidor DNS filtrante próprio, integrado ao inventário e às políticas de rede MikroTik. A R9 publicada permanece como fundação de cache e simulação. A implementação do serviço DNS real é objetivo da V4.6 R10; não está homologada nem publicada nesta decisão. Versão comercial: V1.0 Beta1.

## Fluxo
Clientes de redes autorizadas consultam diretamente o IP do container (UDP e TCP 53), anunciado pelo DHCP ou configurado manualmente. IPv6 via RDNSS/DHCPv6 conforme os clientes e o RouterOS. MikroTik continua sendo gateway. O JekiTik identifica a origem observável, aplica política antes de responder inclusive em cache, resolve nomes permitidos por encaminhadores upstream configuráveis, registra decisão e resposta efetiva e devolve a resposta DNS. O modo inicial de resolvedor encaminhador com cache é suficiente; recursão iterativa completa não é requisito inicial. Não confundir DNS com inspeção de URLs, volume de tráfego ou acesso efetivo a sites.

## Bloqueio e página
Para domínio bloqueado, modo seguro NXDOMAIN ou REFUSED configurável e modo de aviso HTTP por sinkhole A/AAAA apontando para endereço dedicado controlado pelo JekiTik. Não encaminhar consultas bloqueadas aos upstreams; impedir vazamento de endereços reais por outros tipos de resposta, CNAME, HTTPS/SVCB, cache e caminhos IPv6. Não falsificar AD/DNSSEC. Para HTTP, servidor de aviso separado do painel administrativo na porta 80, com logo, domínio sanitizado, categoria e motivo quando comprováveis; mensagem genérica quando não houver vínculo confiável. Portal de aviso acessível também por hostname próprio confiável. Não expor dados de outros clientes, não coletar credenciais, não espelhar sites, não atuar como proxy aberto. HTTPS/HSTS pode impedir aviso no domínio original devido à validação de certificado. Não interceptar TLS, não instalar CA automaticamente nem orientar a ignorar erros. Eventual solução gerenciada para HTTPS exige projeto separado, consentimento e homologação.

## Implantação e segurança
- Serviço opcional e inicialmente desativado em instalações existentes; funcionamento do inventário independente. Modo monitoramento antes de filtragem. Listener restrito à rede/IP autorizado e ACL IPv4/IPv6; sem resolvedor aberto na WAN. Verificar permissões de bind 53 e 80 sob UID/GID 65532 e compatibilidade Apps; não executar como root ou adicionar privilégios amplos por conveniência. Não expor administração 8443 aos clientes por efeito colateral.
- DHCP anuncia DNS diretamente ao cliente, preservando IP de origem; não usar proxy DNS do roteador como padrão se precisar de identificação individual. Não atribuir MAC/identidade se NAT, DHCP dinâmico ou ambiguidade impedir confirmação. IPs, VLANs e exceções são parametrizados, nunca fixos.
- Preservar DNS corporativo, AD e split-horizon por zonas e encaminhamento condicional; proteger serviços essenciais, evitar loops upstream e cache entre políticas incompatíveis. Testar fallback TCP, EDNS, TTL, limites, DNSSEC e IPv6. Sem resolver público como fallback silencioso que contorne filtros; contingência explícita, aprovada, testada, preferencialmente segundo resolvedor filtrante.
- Regras globais e por escopo, precedência determinística e documentada (exceção explícita dentro do escopo; redes/serviços essenciais protegidos); política antes do cache. Agendas, grupos e listas locais/externas com limites, atualização atômica, última versão válida, rollback e auditoria. Não afirmar granularidade não comprovada.
- Consultas UDP/TCP reais distintas de cache histórico R9. Métricas de consulta recebida, decisão, resultado, latência, upstream e cache hit; não afirmar navegação ou usuário humano. Retenção configurável, minimização, acesso restrito, expiração periódica e limites de disco/CPU/RAM.
- Configuração DHCP, DNS, firewall/NAT opcional e mediante aprovação administrativa específica, backup/diff, testes e rollback. Se necessário, redirecionamento DNS 53 apenas nas redes escolhidas com preservação de origem, excluindo o próprio resolver/upstreams e DNS interno. DNS criptografado, VPN, IP direto e cache de clientes podem contornar filtro. Não prometer bloqueio absoluto. Preservar ThreatGuard e demais serviços.
- Manter imagem anterior, logo, descrição do YAML, web setup, segredos, UID/GID, volume, HTTPS do portal e arquitetura ARM64/AMD64. Não promover nova tag antes de CI, build, smoke, digest verificado e documentação do estado real.

## Aceite
Testes de consultas UDP/TCP reais a partir de dois clientes independentes: permitido, bloqueado, exceção, política por origem, subdomínio, CNAME, A/AAAA, falha upstream, DNS interno, cache, mudança de política, logs, página HTTP, limitação HTTPS/HSTS, proteção WAN, reinicialização, persistência, carga e recuperação. Homologação isolada no Munich via Arthur GPT, com aprovação Telegram antes de mudanças. Não alterar produção sem autorização. Manter a R9 vigente até publicação e verificação da R10.

Referências: https://manual.mikrotik.com/docs/network-management/dns/ ; https://manual.mikrotik.com/docs/network-management/dhcp/server/ ; https://help.dnsfilter.com/hc/en-us/articles/1500008113301-Users-see-You-re-connection-is-not-private-or-This-site-is-not-secure-message-instead-of-Block-Page

## Estado da primeira candidata R10

Resolvedor e aviso HTTP implementados, testados em loopback no DEV-01, configuração e regras persistentes, ACL, cache, eventos e prévia DHCPv4. A implementação suporta um IP de escuta por instância, com IPv6 dual-stack ainda pendente; encaminhadores UDP/TCP explicitamente configurados. Escopo IP/CIDR inicial, sem atribuição persistente a dispositivo. Não valida DNSSEC localmente nem intercepta HTTPS. [Matriz da entrega](R10-IMPLEMENTATION.md). A arquitetura completa continua como objetivo, não como declaração de homologação.

A primeira implementação R10 foi publicada e seus digests foram verificados. O catálogo principal aponta para R10, sem ativação automática do DNS. A arquitetura completa continua como objetivo; consultar a matriz de pendências em R10-IMPLEMENTATION.md.

## R11 — compatibilidade de bind

Portas padrão imutáveis no fluxo universal. Capability mínima candidata, configuração desejada e aplicada separadas, diagnóstico de errno e retry. Linux restritivo aprovado, ambiente físico ainda não comprovado. Ver R11-IMPLEMENTATION.md.

## R12

TLS administrativo 443 usa listener com capability mínima; resolução DNS 53 e aviso 80 preservados. Modo monitor identifica would_block, sem bloquear. Motor aplica escopo CIDR, horário semanal e precedência por tipo; cache reavaliado. Ver DNS-POLICY-PRECEDENCE.md.

## R13

Dashboard SQL agrega consultas reais do histórico retido. Não usa cache do RouterOS como contagem de consultas. Modo monitor would_block não é bloqueio efetivo. Motor R12 preservado.
