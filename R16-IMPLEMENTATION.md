# R16 — Configurações: interfaces monitoradas

Versão comercial V1.0 Beta1. Base R15 publicada: a9ac129142c19325932e133db66bb5a499095b11.

- Interfaces monitoradas no topo; cada linha mostra apenas nome, comentário quando existente e checkbox de seleção.
- Separador horizontal e Demais interfaces com seta; lista recolhida por padrão, expansível e recolhível com teclado ou toque.
- Alterações de seleção são salvas automaticamente pelo mecanismo existente. Após confirmação do servidor, a linha muda de grupo; em falha, estado anterior preservado e erro visível.
- Interfaces dinâmicas continuam excluídas da seleção pelo backend; descoberta auxiliar Wi-Fi preservada. Sem alteração de API, SQLite, configuração RouterOS, DNS ou WAN.
- Build TypeScript/Vite e verificação do YAML aprovados. Chromium: regressão R15, lista recolhida, agrupamento, comentários, seleção, falha de persistência simulada, reentrada na tela e layout sem rolagem horizontal em 320, 390, 768 e 1366 px, com fixture isolada da API. TestMonitoredInterfaces aprovado para persistência real no SQLite e exclusão de interfaces dinâmicas, com RouterOS simulado. Aceite físico pendente.
- Instalação independente, preservar IP/volume e catálogo atual. Publicar somente após CI aprovado e conferir digests OCI.

## Publicação R16 para homologação

CI [48444846042](https://github.com/andersonmarinm/jekitik/actions/runs/48444846042) aprovado. Fonte exata: `98c49e38398d26c3c91ecf25569ad418a91a8657`. Índice OCI: `sha256:1f268ecfef5f619ea2c9756d10ac9db8db39cd98fe3e9a992a526e7700d23a1c`; ARM64: `sha256:addc5cd2a124bf32a33c8fada8c47f73446b14adad39a9257c90e7e180a3adbe`; AMD64: `sha256:e3bebe50cb64285c98408fc949fb9d81372b321b29a7b8b39e529ba121266886`. Conferência independente de hashes, commit, usuário 65532:65532 e portas 443/tcp, 53/tcp, 53/udp, 80/tcp aprovada. [YAML independente](https://raw.githubusercontent.com/andersonmarinm/jekitik/main/deploy/apps/jekitik-v46-r16-test.yaml). Catálogo principal preservado, instalação física pendente.
