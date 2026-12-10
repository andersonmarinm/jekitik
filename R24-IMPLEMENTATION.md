# V1.0 Beta3 — V4.6 R24: publicação e histórico de desenvolvimento

## R24 — publicação e verificação pós-lançamento (10/12/2026)

- V1.0 Beta3 / V4.6 R24 publicada no canal Beta às 15:52 BRT; código imutável de referência: 8e01148a3e0178cf186ff442c37d0f005fbbdc0f.
- GitHub Actions [48620442877](https://github.com/andersonmarinm/jekitik/actions/runs/48620442877): verify, smoke OCI AMD64/ARM64, publish e announce aprovados.
- GHCR: `1.0.0-beta.3-v4.6-r24`, alias `1.0.0-beta.2-v4.6-r24` e `beta` correspondem ao índice `sha256:f49d7aeb8c5db64fa3cd603d3363ad5edbd48eba37f5c61ab1d9a59251ef6413`. Stable R19 e R23 imutável preservadas.
- Verificador oficial OCI executado novamente contra o registro real: manifesto publicado idêntico ao manifesto verificado, metadados/arquiteturas aprovados. Regressão Go race de atualização e compatibilidade legada, e i18n (1115 chaves por idioma, escopo parcial) aprovadas.
- Consulta física somente leitura confirmou um container R24 em execução em RB5009; image-id coincide com digest da configuração OCI ARM64. Não houve instalação, reinício ou alteração de rede nesta verificação. TLS do portal: certificado autoassinado não confiável no ambiente de teste; validação não foi desativada. Não equivale à homologação funcional, DNS, backup/rollback ou PWA.
- YAML Beta publicado: https://raw.githubusercontent.com/andersonmarinm/jekitik/main/deploy/apps/jekitik-beta.yaml . Não substituir instalações existentes sem backup e ensaio autorizado. Não promover RC1 ou Stable.

---

**Checkpoint histórico anterior à publicação:**

## Estado
Candidata em desenvolvimento; não publicada. Base R23 e6176fd35883937ba7253d331d54aa3afc7f9fb3. A R23 permanece no canal Beta e R19 no Stable. Nenhuma alteração física nos roteadores.

## Entregas locais
- Preservadas as alterações existentes de preferência de idioma por usuário, detecção automática com fallback EN, layout compacto e traduções prévias.
- Traduções de controle de acesso, fabricantes/tipos/confiança e rótulos de dispositivos, métricas WAN, Dashboard DNS e categorias, listas externas/telemetria, servidor DNS, assistente de conexão, horários e componentes móveis.
- 919 chaves em cada catálogo PT-BR/EN/ES; paridade não representa cobertura integral. Valores de protocolo, decisões, categorias e regras enviados ao backend permanecem canônicos; nomes livres fornecidos pelo usuário não são traduzidos.
- Build React/TypeScript/Vite e teste de catálogos aprovados; suíte Go race/vet aprovada; suíte Chromium existente e testes extras PT/EN/ES passaram. O primeiro novo teste falhou por expressão inválida de seletor e foi corrigido, com nova execução aprovada.
- R23 e Stable verificados diretamente no GHCR, com manifestos multiarch. R24 inexistente no registry; nenhum pipeline R24 disparado.

## Limitações
O original quadrado lg-IT.webp não foi recuperado; as variantes completas existentes foram preservadas. Auditoria integral de traduções frontend/backend, mensagens dinâmicas e PWA ainda pendente. O bundle JS passou de 500 kB minificado (aviso Vite). A R23 valida exclusivamente o formato de tag beta.2; preparar transição retrocompatível antes da publicação Beta3. Não há YAML R24 final nem digest R24.

Ver R24-PENDING-TASKS.md.

## Checkpoint 2 — Beta3 R24 (candidata local, não publicada)

- Metadados Go/React/OCI atualizados para V1.0 Beta3 e R24; YAML de teste e canal Beta preparados, mantendo API nativa, descrição oficial e default-credentials.
- Contrato de atualização retrocompatível: tag oficial 1.0.0-beta.3-v4.6-r24 e alias imutável 1.0.0-beta.2-v4.6-r24 para a R23. O manifesto mantém Version=V1.0 Beta2 como versão do protocolo, sem campos desconhecidos. O pipeline verifica ambos os digests antes de promover apenas Beta, exige dispatch na branch release/v4.6-r24 e protege R23/Stable. Verificador Python e testes offline passaram; fluxo GHCR real não executado.
- 1067 chaves por idioma; códigos estáveis para 114 erros HTTP estáticos, mantendo o campo error legado; localização de erros retidos na troca de idioma. Interpolação e pluralização com Intl, refinamento de DNS e aviso PWA sob o contexto de idioma. Detecção regional, fallback inglês, isolamento de preferência por usuário e paridade de parâmetros testados.
- Build com Node 24.24.0, npm 11.21.3 e Go 1.26.11; NPM audit: zero vulnerabilidades reportadas na execução. Divisão do JS: aplicação 172,77 kB, traduções 184,75 kB, dependências 223,78 kB; sem aviso Vite de chunk >500 kB. Total não foi reduzido pelo simples split.
- Go race/vet, build, teste de catálogos, verificador OCI em fixtures, Chromium (incluindo código de erro PT/EN/ES, ordem dos controles e preservação dos estados) aprovados. 61 capturas de laboratório em /opt/development/jekitik-continuity/r24-evidence-2. Fixtures não constituem homologação física.
- GHCR conferido: Stable e R23/Beta preservados; tags R24 oficial e alias retornaram 404. Não houve push de código R24, pipeline oficial R24 ou publicação OCI. Logo original lg-IT.webp ainda não localizada. Auditoria integral de textos dinâmicos, acessibilidade, PWA em dispositivos reais, comparativo CPU/RAM, segurança/OCI CI e homologação física seguem pendentes.

## Checkpoint 3 — preparação de lançamento, 10/12/2026 (não publicada)

- Catálogos PT-BR/EN/ES com 1115 chaves cada. Mais 48 chaves de diagnósticos de comunicação e validação do assistente, incluindo HTTP dinâmico e leitura obrigatória, preservando códigos, dados técnicos e detalhes desconhecidos. Chaves de renderização React estáveis.
- Node 24: build e teste real do módulo de tradução aprovados, inclusive mensagens SSH, HTTP 503, interpolação de identidade, erro HTTP estável e singular/plural. Regressão Chromium concluída sem falhas.
- govulncheck v1.1.4: nenhuma vulnerabilidade encontrada. Gitleaks 8.28.0 com checksum oficial: nenhum segredo encontrado no checkout e nos 3 commits disponíveis (checkout shallow; auditoria integral no CI pendente). Teste Linux em namespace de rede isolado aprovado: sem capability portas baixas recusadas; com capability mínima, UID 65532, HTTPS 443, DNS TCP/UDP 53 e HTTP 80 aprovados; reinício preservou filtragem.
- Evidências: /opt/development/jekitik-continuity/r24-evidence-3. Não foram geradas imagens OCI nesta etapa.
- O arquivo original lg-IT.webp segue indisponível. Git push direto sem autenticação no DEV-01; GitHub connector é a alternativa para transportar o código. R23 continua no GitHub, sem branch R24 enviada. Não houve publicação, promoção de canal ou alteração de produção.

## Checkpoint 4 — logo original e validação visual (10/12/2026)

- Original lg-IT.webp recebido do proprietário, 888×876 px, 3036 bytes, SHA-256 1b2cac31c7a298d64f885c43bb1f626f0570289e22359e43be28a84324b3d16d. Arquivo preservado byte a byte, sem recorte ou transformação.
- Logo exibida exclusivamente no rodapé compacto desktop; variantes completas preservadas no menu expandido, login e menu móvel. Largura e eixo central iguais à imagem superior, proporção original mantida. Primeiro teste detectou diferença de espaçamento; CSS corrigido e regressão Chromium completa aprovada nos temas claro/escuro. Evidências em /opt/development/jekitik-continuity/r24-evidence-4/r24-itexpert-compact-{light,dark}.png.
- Build Node24 aprovado. 1115 chaves por catálogo. Auditoria integral de tradução e homologação física permanecem pendentes. Preparação de CI sem publicação automática; Stable e R23 preservados.
