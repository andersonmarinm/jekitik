# JekiTik — Matriz de prontidão para V1.0 RC1

Marco inicial: V1.0 Beta2.1. R18 publicada nos canais Stable/Beta; R19 em consolidação (CI original [48459388684](https://github.com/andersonmarinm/jekitik/actions/runs/48459388684) falhou no teste Chrome, sem OCI; correção 727c81c16a59892400711030266ff0232877c317). O administrador confirmou a descoberta de dispositivos e redes Wi-Fi após instalação/configuração da R18 no Munich. Isso não equivale ao aceite físico da R19.

## Método
24 critérios de aceite, peso unitário. Só “Homologado” conta como concluído, com evidência do escopo exato. Testes locais, simulações e código implementado não contam como homologação física. P0 impede RC1, P1 obrigatório antes da RC1, P2 desejável, P3 pós-RC1. Percentual inicial 4/24 = 16,7%. Sem estimativa de prazo. Revalidar critérios afetados em cada revisão. RC1 exige autorização explícita.

| ID | Critério de aceite | Prioridade | Estado | Evidência / próxima ação |
|---|---|---|---|---|
| 01 | Integração RouterOS API nativa e leitura no RB5009 | P0 | Homologado | R18: screenshot API conectado, RB5009UG+S+, RouterOS 7.26rc2; confirmação do administrador |
| 02 | Descoberta básica de dispositivos e Wi-Fi após selecionar interfaces | P0 | Homologado | R18: administrador confirmou funcionamento em nova instalação; não implica todos os protocolos/topologias |
| 03 | DNS monitoramento e filtro UDP/TCP (amostra controlada) | P0 | Homologado | R14: 22 consultas em monitoramento, 28/28 em filtragem, 16 bloqueadas/12 permitidas; revalidar regressão na candidata |
| 04 | WAN: coleta de contadores e exibição de tráfego em RB5009 | P1 | Homologado | R13/R14 e screenshot R18 com taxa observada; não implica todas as topologias |
| 05 | Assistente inicial com seleção explícita e primeira sincronização | P0 | Parcialmente implementado | Onboarding de conexão existe; caso R18 sem interfaces produziu dashboard zerada; fluxo deve ser testado |
| 06 | Estados claros de inventário vazio, parcial e indisponível | P1 | Parcialmente implementado | sync informa estados; falta aviso direto e recuperação parcial segura |
| 07 | Inventário IPv4/IPv6, CAPsMAN, VLAN, identidade e overrides em topologias variadas | P1 | Implementado, aguardando homologação | Testes transportes e inventário; validar casos físicos e falhas |
| 08 | Atualização efetiva entre revisões sem reinstalação | P0 | Parcialmente implementado | R17/R18: mecanismo assistido, sem execução direta; requer autorização administrativa e agente externo |
| 09 | Canais, changelog e verificação de digest | P1 | Implementado, aguardando homologação | R17/R18 manifests e CI; testar detecção e mudança de canal em instalação física |
| 10 | Histórico e validação pós-update, retorno seguro | P0 | Pendente | Teste ponta a ponta de duas revisões com mesma identidade, dados, saúde e rollback |
| 11 | Backup consistente SQLite e restauração integral do volume/segredos | P0 | Parcialmente implementado | VACUUM INTO e quick_check em teste; restauração de volume JekiTik nesta revisão ainda não comprovada |
| 12 | Regras DNS escopo/dispositivo/horário/exceções | P1 | Implementado, aguardando homologação | R12 prioridade e testes; validar fisicamente horários e políticas por cliente |
| 13 | Listas externas e cobertura (adulto/apostas/malware/phishing/publicidade/rastreamento) | P1 | Parcialmente implementado | Importação R14 testada em DEV-01; cobertura e recursos RB5009 pendentes |
| 14 | Evasão DNS e IPv6, limites e implantação autorizada | P1 | Parcialmente implementado | ACL, DNS TCP/UDP e guia DHCP manual; sem interceptação DoH/DoT automática; documentar/validar |
| 15 | WAN múltiplos links, resets e topologia sem duplicação | P1 | Implementado, aguardando homologação | R13 testes; seleção default-route e topologias complexas pendentes |
| 16 | UI final desktop, temas e menu R19 | P1 | Implementado, aguardando homologação | Protótipo aprovado; CI R19 original falhou; revalidar |
| 17 | iPhone/iPad/PWA físicos e cache/atualização | P1 | Parcialmente implementado | Capturas de smartphone, Chromium responsivo; aceite conjunto pendente |
| 18 | Segurança auth/sessões/CSRF/XSS/injeção/SSRF e credenciais | P0 | Parcialmente implementado | Testes existentes; auditoria RC1 dirigida e correções pendentes |
| 19 | Menor privilégio, TLS, portas e ACL DNS | P0 | Implementado, aguardando homologação | R11/R14 capability e DNS físico; conferir configuração candidata e adversarial |
| 20 | Dependências, SBOM, segredos e licenças | P0 | Parcialmente implementado | CI npm audit, govulncheck, Gitleaks, SBOM; revisão completa e licenças individuais pendentes |
| 21 | Desempenho físico ARM64 e AMD64 (CPU/RAM/latência/QPS/listas/SQLite) | P1 | Parcialmente implementado | Amostras anteriores não cobrem carga e revisão candidata |
| 22 | Estabilidade prolongada e recuperação de indisponibilidade | P0 | Pendente | Definir teste isolado prolongado e registrar falhas/recovery |
| 23 | Documentação essencial e requisitos compatíveis | P1 | Parcialmente implementado | Guias existentes; completar manual, requisitos e limitações verificadas |
| 24 | Regressão final, promoção e autorização RC1 | P0 | Bloqueado | Depende de todos P0/P1 e aceite explícito; não publicar RC1 |

## Prioridades de execução
1. Consolidar R19 sem sobrescrever tags publicadas. Corrigir CI, verificar OCI e manifests; não promover build reprovado.
2. Beta R20: onboarding com etapa de interfaces e estados de descoberta, preservando logon e configurações existentes; testar recuperação de falhas sem falsos offline.
3. Update real por administrador/agent autorizado, backup integral e recuperação. Sem ampliar conta RouterOS de leitura.
4. Cobertura DNS, segurança, topologias e benchmark em bancada isolada.
5. Aceite físico e matriz final antes de RC1.

## Segurança operacional
Não modificar Munich, DHCP, NAT, firewall, permissões, volumes de produção nem executar restart sem autorização apropriada. Não considerar backup SQLite como backup integral. Canais Stable e Beta independentes, revisão imutável, rollback compatível. Nenhum número de desempenho é inferido de fixtures.
