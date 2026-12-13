# JekiTik V1.0 Beta3 — V4.6 R25 — candidata

## Estado
Base oficial R24 (8e01148a3e0178cf186ff442c37d0f005fbbdc0f). Desenvolvimento independente. Não publicada. R24, R23 e Stable R19 preservadas. Não houve alteração física de roteadores.

## Entregas
- Página pública HTTP de bloqueio independente do login, com idioma PT-BR/EN/ES por Accept-Language. Rota explícita /blocked no portal, limitada à ACL e configuração de aviso ativa. Host bloqueado que chega ao listener HTTPS, depois do handshake existente e fora da identidade do certificado administrativo, não recebe a SPA/login. Não há interceptação TLS nem garantia de aviso transparente para HTTPS/HSTS. A origem do relato físico ainda não foi reproduzida.
- Dashboard: quadro inferior removido; informações de cobertura e simulação disponíveis recolhidas na seção de origens. Nove cards abrem o Log DNS com período e filtros. Limites de snapshot (início e último ID) preservados, sujeitos à retenção e limpeza. IPs/domínios agrupados e paginados; cache e latência consultáveis. Permitidas inclui would_block, sem confundir simulação com bloqueio efetivo.
- Regras manuais no Log DNS: abas liberados/bloqueados, pesquisa, inclusão, edição e remoção. Reutiliza dns_rules, auditoria e recarga do resolvedor. Renomeação em transação, conflito de domínio/estado rejeitado. Exclusão devolve a avaliação às outras políticas, sem alterar histórico. Autenticação e confirmação em filtragem ativa preservadas.
- Sobre o JekiTik: IT Expert; Anderson M. Matozinhos; anderson@itexpert.com.br clicável; GNU GPLv3 e GitHub. Logo horizontal existente por tema efetivo (preto/claro, branco/escuro), logo quadrada do menu mantida. Rodapé institucional.
- Atualizador: diagnósticos sanitizados de DNS, certificado, timeout e redirecionamento; sem redução de segurança. Causa do incidente na rede física ainda desconhecida.
- Versão técnica R25; tag comercial beta.3 e alias de protocolo beta.2 previstos. Manifesto legado preservado. Workflow exige dispatch explícito, testes e preservação das tags R24/R23/Stable; não promover por push.
- Novos testes Go de aviso, CRUD, filtros e compatibilidade; Chromium estendido para cards, marca e regras manuais. 1133 chaves por idioma; paridade não prova cobertura integral.

## Validação
Consulte os resultados do CI da candidata e a documentação de continuidade. Testes locais não equivalem a homologação física. Nenhuma imagem R25 ou digest anunciado até confirmação oficial.

## Distribuição prevista
Imagem: ghcr.io/andersonmarinm/jekitik:1.0.0-beta.3-v4.6-r25. YAML candidato em deploy/apps/jekitik-v46-r25-test.yaml; NÃO instalar antes de verificação CI/OCI. Canal oficial móvel permanece R24 enquanto não houver publicação verificada. Rollback preserva R24 e snapshot consistente anterior.

## Segurança — checkpoint de compilação
A primeira regressão completa Go race e Chromium passou com Go 1.26.11. Govulncheck retornou código 3: GO-2026-7052, GO-2026-7051 e GO-2026-7049, bloqueando o lançamento. Toolchain Go 1.26.12 recuperada por SHA-256 oficial (625e6b3f7170876645a980a9c5813c1bba8b3182ba2d06f002b8dcbb599b9f1f); golang.org/x/net atualizado de v0.63.0 para v0.64.0. go.mod, go.sum, Dockerfile e CI consistentes. Nova análise govulncheck v1.1.4: nenhuma vulnerabilidade encontrada. A regressão com a toolchain corrigida deve ser confirmada separadamente; não presumir sucesso do pipeline oficial.
