# JekiTik — Matriz de prontidão para V1.0 RC1

Marco inicial: V1.0 Beta2.1. R19 consolidada nos canais Stable e Beta após correção do teste visual (CI [48461061656](https://github.com/andersonmarinm/jekitik/actions/runs/48461061656), commit 727c81c16a59892400711030266ff0232877c317, OCI sha256:0174ab534320016af91263bf6bfc3fd3bce8e09a87a1e8600d80827beb0d816a). R20 publicada no canal Beta, commit 0c756074479539c8f9a20f69a133e7bb6f154942. Administrador confirmou descoberta básica de dispositivos e Wi-Fi na R18 no Munich; aceite físico da R19/R20 pendente.

## Método
24 critérios de aceite, peso unitário. Só “Homologado” conta como concluído, com evidência do escopo exato. Testes locais, simulações e código implementado não contam como homologação física. P0 impede RC1, P1 obrigatório antes da RC1, P2 desejável, P3 pós-RC1. Percentual inicial 4/24 = 16,7%. Sem estimativa de prazo. Revalidar critérios afetados em cada revisão. RC1 exige autorização explícita.

| ID | Critério de aceite | Prioridade | Estado | Evidência / próxima ação |
|---|---|---|---|---|
| 01 | Integração RouterOS API nativa e leitura no RB5009 | P0 | Homologado | R18: screenshot API conectado, RB5009UG+S+, RouterOS 7.26rc2; confirmação do administrador |
| 02 | Descoberta básica de dispositivos e Wi-Fi após selecionar interfaces | P0 | Homologado | R18: administrador confirmou funcionamento em nova instalação; não implica todos os protocolos/topologias |
| 03 | DNS monitoramento e filtro UDP/TCP (amostra controlada) | P0 | Homologado | R14: 22 consultas em monitoramento, 28/28 em filtragem, 16 bloqueadas/12 permitidas; revalidar regressão na candidata |
| 04 | WAN: coleta de contadores e exibição de tráfego em RB5009 | P1 | Homologado | R13/R14 e screenshot R18 com taxa observada; não implica todas as topologias |
| 05 | Assistente inicial com seleção explícita e primeira sincronização | P0 | Implementado, aguardando homologação | R20: TestInitialInventoryWizard e Chromium aprovados; instalação física e mesmo volume pendentes |
| 06 | Estados claros de inventário vazio, parcial e indisponível | P1 | Implementado, aguardando homologação | R20: aviso, estados e retenção parcial testados; fontes Wi-Fi opcionais e validação física pendentes |
| 07 | Inventário IPv4/IPv6, CAPsMAN, VLAN, identidade e overrides em topologias variadas | P1 | Implementado, aguardando homologação | Testes transportes e inventário; validar casos físicos e falhas |
| 08 | Atualização efetiva entre revisões sem reinstalação | P0 | Parcialmente implementado | R17/R18: mecanismo assistido, sem execução direta; requer autorização administrativa e agente externo |
| 09 | Canais, changelog e verificação de digest | P1 | Implementado, aguardando homologação | R17/R18 manifests e CI; testar detecção e mudança de canal em instalação física |
| 10 | Histórico e validação pós-update, retorno seguro | P0 | Pendente | Teste ponta a ponta de duas revisões com mesma identidade, dados, saúde e rollback |
| 11 | Backup consistente SQLite e restauração integral do volume/segredos | P0 | Parcialmente implementado | VACUUM INTO e quick_check em teste; restauração de volume JekiTik nesta revisão ainda não comprovada |
| 12 | Regras DNS escopo/dispositivo/horário/exceções | P1 | Implementado, aguardando homologação | R12 prioridade e testes; validar fisicamente horários e políticas por cliente |
| 13 | Listas externas e cobertura (adulto/apostas/malware/phishing/publicidade/rastreamento) | P1 | Parcialmente implementado | Importação R14 testada em DEV-01; cobertura e recursos RB5009 pendentes |
| 14 | Evasão DNS e IPv6, limites e implantação autorizada | P1 | Parcialmente implementado | ACL, DNS TCP/UDP e guia DHCP manual; sem interceptação DoH/DoT automática; documentar/validar |
| 15 | WAN múltiplos links, resets e topologia sem duplicação | P1 | Implementado, aguardando homologação | R13 testes; seleção default-route e topologias complexas pendentes |
| 16 | UI final desktop, temas e menu R19 | P1 | Implementado, aguardando homologação | Protótipo aprovado; CI R19 corrigido e aprovado; aceite físico pendente |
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

## Evidências do ciclo R20

- R19: CI corrigido integralmente aprovado, manifesto e alias Stable/Beta verificados pelo mesmo digest, ARM64/AMD64, tags anteriores preservadas.
- R20: build, Go vet, 65 testes/subtestes aprovados com race detector, 0 falhas, 3 skips (TestR14SourceFiles, TestR14LiveHTTPSImport, TestManagedTLSModes), Chromium aprovado com fixtures. Nova tabela inventory_setup compatível com migração aditiva; coleta parcial preserva metadados anteriores e não expira dispositivos ausentes. Sem alteração no Munich. CI candidato [48462435039](https://github.com/andersonmarinm/jekitik/actions/runs/48462435039) concluído com sucesso (verificação, ARM64, AMD64, publicação OCI e anúncio). Manifesto e YAML Beta conferidos; Stable R19 preservada.
- Prontidão permanece **4/24 = 16,7%**, pois novos recursos não foram homologados fisicamente.
- Próximo ciclo P0: atualização ponta a ponta em instância de bancada com volume preservado, confirmação do digest antes/depois, backup integral, histórico, verificação pós-restart e rollback; arquitetura de privilégio separado e autorização individual. Protocolo atual valida versão comercial Beta2 estrita: antes da RC1, introduzir migração compatível de metadados e testar atualização por clientes R17–R20, sem trocar prematuramente manifesto aceito.

- Publicação R20 confirmada em 10/12/2026 às 00h17 BRT. Digest OCI `sha256:d48e95417502b61b477b8a2ce7e1a54d64975c2439d358a4766ca4b7470436b5`. Homologação física e atualização entre revisões permanecem pendentes.

## Ciclo R21 — simplificação do bloqueio por aplicativo

R21 publicada no canal Beta em 10/12/2026 às 06h38 BRT. [CI 48515685244](https://github.com/andersonmarinm/jekitik/actions/runs/48515685244) integralmente aprovado. Commit `1fca07a3f8d79390cb6736b072897435cf82a071`; OCI `sha256:457469114ec17c70e84fb1897503ee264b6b55a578d73a7d850074456d6088c9`. Stable R19 preservada. Manifestos e YAMLs conferidos. 65 testes/subtestes locais aprovados, 0 falhas, 3 skips; Chromium validou layout em 320/390/768/1280 px nos dois temas e gravação/remoção de regra específica. Motor DNS inalterado. Aceite físico da R21 pendente.

R20 no Munich: teste DNS de 44 consultas a partir de 10.30.35.48, todas respondidas; A UDP/TCP e AAAA UDP/TCP. Latência repetida média 12,2 ms, primeira rodada com máximo de 3726,6 ms. Persistência dos eventos e filtragem ativa ainda precisam de validação; não inferir bloqueio local a partir de IP reservado retornado. Prontidão mantida em 4/24 (16,7%). Nenhuma configuração do Munich modificada.
