# R16 — Configurações: interfaces monitoradas

Versão comercial V1.0 Beta1. Base R15 publicada: a9ac129142c19325932e133db66bb5a499095b11.

- Interfaces monitoradas no topo; cada linha mostra apenas nome, comentário quando existente e checkbox de seleção.
- Separador horizontal e Demais interfaces com seta; lista recolhida por padrão, expansível e recolhível com teclado ou toque.
- Alterações de seleção são salvas automaticamente pelo mecanismo existente. Após confirmação do servidor, a linha muda de grupo; em falha, estado anterior preservado e erro visível.
- Interfaces dinâmicas continuam excluídas da seleção pelo backend; descoberta auxiliar Wi-Fi preservada. Sem alteração de API, SQLite, configuração RouterOS, DNS ou WAN.
- Build TypeScript/Vite e verificação do YAML aprovados. Chromium: regressão R15, lista recolhida, agrupamento, comentários, seleção, falha de persistência simulada, reentrada na tela e layout sem rolagem horizontal em 320, 390, 768 e 1366 px, com fixture isolada da API. TestMonitoredInterfaces aprovado para persistência real no SQLite e exclusão de interfaces dinâmicas, com RouterOS simulado. Aceite físico pendente.
- Instalação independente, preservar IP/volume e catálogo atual. Publicar somente após CI aprovado e conferir digests OCI.
