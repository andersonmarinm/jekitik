# R24 — pendências pós-publicação (10/12/2026)

## Concluídos
- Logo original, cabeçalho, testes locais e CI oficial multiarch.
- Publicação Beta R24, verificação de tag canônica/alias/manifesto/YAML, preservação da Stable R19 e R23.
- Inventário físico somente leitura: R24 em execução e identidade da configuração OCI ARM64 conferida. Isso não comprova homologação funcional.

## Correção solicitada para a próxima revisão — 12/12/2026

**BUG-DNS-BLOCK-AUTH — Página de bloqueio pública, sem autenticação (pendente).**

Relato do proprietário: ao tentar acessar um domínio bloqueado (ex.: globo.com ou conteúdo adulto), o visitante recebe a tela de login do JekiTik pedindo usuário e senha, em vez do aviso de bloqueio. Corrigir na próxima revisão técnica (R25 se mantida a sequência), sem modificar a R24 publicada.

Critérios de aceite:
- Exibir página de aviso de bloqueio sem login, sessão, cookie de autenticação ou redirecionamento ao login, quando o cliente for encaminhado ao serviço HTTP de aviso.
- Manter o painel administrativo, APIs, configurações, logs e ações de liberação/bloqueio protegidos pela autenticação existente; não expor dados privados na página pública.
- Testar usuário anônimo, domínio bloqueado manualmente e por categoria, e domínio permitido; verificar que a página pública não permite contornar a política e que o portal administrativo continua protegido.
- Preservar a limitação do HTTPS/HSTS: DNS filtrante não pode garantir redirecionamento transparente de sites HTTPS para uma página de aviso sem erro de certificado. Não interceptar TLS, não desativar validação nem instalar CA nos clientes para contornar esse limite. Validar separadamente os comportamentos HTTP e HTTPS.
- Estado: relato registrado; causa técnica ainda não diagnosticada; implementação, testes e publicação pendentes. Não alterar produção nesta etapa.

## Pendentes
1. Homologar portal com certificado confiável obtido por procedimento administrativo autorizado; não desativar TLS. Validar login, configuração RouterOS e coleta em bancada isolada.
2. Auditoria integral PT-BR/EN/ES (erros e diagnósticos dinâmicos, acessibilidade, pluralização, regionalização); 1115 chaves não equivalem a cobertura integral.
3. Validar DNS e políticas, instalação nova/primeira sincronização, reinício e persistência, sem alterar a rede ou produção.
4. Homologar PWA instalada, Safari/iPhone/iPad, Firefox e Edge; medir CPU/RAM no RB5009 com cenário comparável à R23.
5. Backup consistente e restauração em bancada, atualização R23 → R24 e rollback físico. Não presumir R23 instalada fisicamente.
6. Não sobrescrever tags ou código de release imutável; eventuais correções de código exigem nova revisão. Não promover RC1 ou Stable sem autorização e aceite.


---

## Registro histórico pré-publicação

# R24 — critérios ainda não concluídos

1. CONCLUÍDO: original lg-IT.webp incorporado, SHA-256 verificado e teste de alinhamento nos dois temas aprovado. Variantes completas preservadas.
2. Auditoria integral em PT/EN/ES de todas as telas, estados vazios, erros dinâmicos e diagnósticos originados no backend (114 mensagens HTTP estáticas já codificadas e diagnósticos de comunicação ampliados). Eliminar textos fixos restantes, revisar parâmetros estruturados, acessibilidade e regionalização. Validar PWA real e navegação em Safari, iPhone/iPad, Firefox e Edge; 1115 chaves não equivalem a 100% de cobertura.
3. Comparativo físico de CPU/RAM com R23; medir também instalação DNS e atualização/rollback autorizadas sem alterar produção.
4. Confirmar workflow R24 em CI; testes locais de Node24, NPM audit, Go race/vet, Chromium e fixtures de manifesto aprovados. govulncheck, Gitleaks (checkout shallow) e Linux restrito também aprovados localmente. Ainda executar CI oficial com histórico completo e OCI smoke ARM64/AMD64. Git push direto sem autenticação; transportar via conector GitHub após consolidar a candidata.
5. Somente após critérios obrigatórios: criar branch release/v4.6-r24 e executar workflow_dispatch publish_beta=true. O plano usa tag canônica beta.3 e alias beta.2 imutáveis; ambos devem apontar ao mesmo índice. Verificar digest e OCI invariants antes de mover beta. Preservar Stable R19 e tag R23. Se falhar a promoção após criar tags, não sobrescrever; verificar estado e reconciliar mediante autorização já concedida.
6. Verificar digest no GHCR e manifestação Beta no main, YAML oficial, notas, compatibilidade física e backup/rollback. Não promover RC1. Não anunciar R24 como publicada enquanto faltarem evidências.
