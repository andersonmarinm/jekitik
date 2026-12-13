# R25 — critérios pendentes até evidência
- Confirmar suite final de testes locais e CI oficial: Node/Go, i18n, Chrome, Gitleaks com histórico, govulncheck, Linux restrito e smoke OCI ARM64/AMD64; corrigir falhas sem baixar critérios.
- Homologar aviso público HTTP em rede isolada; separar limitação HTTPS/HSTS e confirmar causa do login relatado. Confirmar DNS e regras, atualização do resolvedor, persistência, UI e métricas em RouterOS.
- Investigar falha HTTPS de atualização a partir da instância autorizada específica; diagnósticos do código não provam causa da rede.
- Auditoria integral PT-BR/EN/ES, Safari/iPhone/iPad, Edge, Firefox e PWA instalada; benchmark físico comparável à R24.
- Backup/restauração consistente, instalação nova e atualização R24→R25 e rollback R25→R24 em bancada isolada, sem alterar produção.
- Somente após critérios obrigatórios: dispatch oficial publish_beta=true na release/v4.6-r25, verificar tags/digests, mover Beta e anunciar YAML. Não sobrescrever R24, R23 ou Stable R19. Não promover RC1.
