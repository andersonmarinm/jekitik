# R15 — Monitor de tráfego e gráfico DNS por categoria

Versão comercial V1.0 Beta1. Base publicada R14: 0a45d6e894e41b4ca77c0119f50239e8d01713d7. Inclui a alteração de menu registrada em dev/v4.6-r15 (e184b068cf1b6f04474ea064bc66b0c222bf7d7d).

## Escopo implementado
- Menu, breadcrumb, título e descrição: Monitor de tráfego. Mantém o módulo WAN, ícone, seleção e coleta existentes; não implica QoS.
- Dashboard, quadro Consultas por categoria: SVG centralizado com largura de até 260 px, total de consultas e rótulo no centro. Legenda abaixo em duas colunas, cada item contendo exclusivamente bolinha da cor e nome. Em ausência de dados, estado explícito sem inventar métricas. Layout vertical também em desktop.
- Paleta semântica fixa para todas as 28 categorias conhecidas, fallback determinístico por nome. Streaming de vídeo vermelho, música rosa, redes sociais azul, mensageria verde, IA roxo, conteúdo adulto laranja, jogos violeta, apostas amarelo, não classificados cinza. Nenhuma dependência da posição no ranking ou período.
- Selecionar uma fatia ou legenda revela detalhes quantitativos em área separada, fechável: consultas, percentual, permitidas, bloqueadas, seriam bloqueadas, erros. Teclado suportado. Link para categoria configurável no Filtro DNS; Não classificados não é regra configurável. Troca de período fecha os detalhes. O quadro não altera políticas.
- Sem mudanças nos fontes Go, esquema SQLite, histórico DNS, algoritmo de classificação ou monitoramento WAN. Sem alteração na R14 publicada. YAML independente R15; preservar IP e volume próprios, catálogo principal e revisão de rollback.

## Verificação DEV-01
Build TypeScript/Vite e binário Go aprovados. Chromium: regressão R14 e novas verificações: legenda sem números, cores iguais entre fatias e bolinhas, cor estável com mudança de período e ranking, detalhes fecháveis, teclado, navegação para categoria no DNS e título Monitor de tráfego. Layout verificado em 320, 360, 390, 430, 768, 1024, 1366 e 1920 px nos temas claro e escuro, com rosca centralizada e legenda abaixo, sem overflow horizontal. Dados dos testes são fixtures locais. Aceite físico iPhone/iPad pendente. CI e publicação OCI devem ser verificados antes de instalar.
