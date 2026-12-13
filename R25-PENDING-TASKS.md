# R25 — pendências após publicação (13/12/2026)

## Publicação confirmada — 13/12/2026

R25 publicada exclusivamente no Beta às 06:08 BRT, commit 27fcc007e7b5518ec47e20001de97b3c17a83d2a. Execução [158](https://github.com/andersonmarinm/jekitik/actions/runs/49090479798): verify, smoke OCI ARM64/AMD64, publish e announce concluídos com sucesso. Verificador oficial executado novamente contra GHCR. Índice OCI sha256:34337f9909821c618a479db476b73e8df0f777bca58680304db4924ee9aaadc1; tags beta, 1.0.0-beta.3-v4.6-r25 e alias 1.0.0-beta.2-v4.6-r25 idênticas. Stable R19, R23 e R24 preservadas. Manifesto Beta e YAML oficial em main conferidos. Changelog de publicação já anunciado pelo pipeline em main.

**Homologação física continua pendente.** A publicação foi acionada manualmente pelo proprietário; não equivale ao aceite físico. Não substituir produção sem backup e ensaio isolado; não promover RC1/Stable. Nenhum roteador alterado nesta conferência.

## Pendências reais
- Homologar aviso HTTP público em bancada isolada; HTTPS/HSTS mantém limitações; reproduzir a causa do login relatado.
- Validar DNS, regras, persistência, métricas, atualização do resolvedor e UI no RouterOS físico.
- Investigar falha HTTPS do atualizador na instalação específica autorizada.
- Auditoria integral PT-BR/EN/ES, Safari/iPhone/iPad, Edge, Firefox, PWA instalada e benchmark físico comparável à R24.
- Backup/restauração, instalação nova, atualização R24→R25 e rollback R25→R24 em bancada isolada; sem alterar produção.

## Histórico pré-publicação

# R25 — critérios pendentes até evidência
- Confirmar suite final de testes locais e CI oficial: Node/Go, i18n, Chrome, Gitleaks com histórico, govulncheck, Linux restrito e smoke OCI ARM64/AMD64; corrigir falhas sem baixar critérios.
- Homologar aviso público HTTP em rede isolada; separar limitação HTTPS/HSTS e confirmar causa do login relatado. Confirmar DNS e regras, atualização do resolvedor, persistência, UI e métricas em RouterOS.
- Investigar falha HTTPS de atualização a partir da instância autorizada específica; diagnósticos do código não provam causa da rede.
- Auditoria integral PT-BR/EN/ES, Safari/iPhone/iPad, Edge, Firefox e PWA instalada; benchmark físico comparável à R24.
- Backup/restauração consistente, instalação nova e atualização R24→R25 e rollback R25→R24 em bancada isolada, sem alterar produção.
- Somente após critérios obrigatórios: dispatch oficial publish_beta=true na release/v4.6-r25, verificar tags/digests, mover Beta e anunciar YAML. Não sobrescrever R24, R23 ou Stable R19. Não promover RC1.
