# Checklist de homologação

| Plataforma | Arquitetura | Estado |
|---|---|---|
| MikroTik RB5009, variante e build RouterOS a registrar | ARM64 | Prioritária, aguardando ensaio físico |
| Host Linux para desenvolvimento | AMD64 | Alvo complementar de build |
| Outros equipamentos e ARM32 | Variável | Avaliação futura |

- [ ] Registrar variante, CPU, RAM, armazenamento, versão, pacote e modo Container.
- [ ] Implantar OCI ARM64, VETH e volume externo EXT4 em bancada.
- [ ] Validar inicialização, persistência após recriação e restauração.
- [ ] Confirmar API HTTPS, redes gerenciadas, WANs e preservação de acesso administrativo.
- [ ] Validar IPv4, IPv6, VLANs, múltiplas WANs, DNS, políticas, filas e FastTrack.
- [ ] Simular reinícios, perda de armazenamento, queda do DNS e atualização de listas.
- [ ] Validar interface móvel, PWA, segurança, backup, rollback e desinstalação.
- [ ] Registrar medições conforme RB5009-BENCHMARK.md.

## Evidência de desenvolvimento

- [x] Build TypeScript/Vite com marca e ícones estáticos.
- [x] Testes Go de instalação, login, sessões, logout, controle de origem, persistência SQLite e simulação REST HTTPS.
- [x] Certificado TLS RouterOS desconhecido recusado e CA de teste aceita.
- [x] Inventário sintético com escopo por interface, correlação por MAC, OUI, coleta parcial, marcação offline e edição local.
- [x] Chrome desktop e viewport móvel de 390 px. Ver [capturas com dados sintéticos](docs/evidence/README.md).
- [x] Auditoria Gitleaks do checkout e histórico alcançável. Zero alertas e zero commits.
- [ ] Validar com as referências visuais aprovadas e executar a matriz completa de navegadores.
- [ ] Instalar e medir em RB5009 físico.

O repositório ainda é local. O código-fonte está licenciado sob GPL-3.0-only. Não há release homologada nem pacote público.

## Execução local das imagens

- [x] Build OCI ARM64 e AMD64 usando Docker 29.5.2 em uma VM Colima ARM64.
- [x] Inicialização HTTPS, primeiro acesso, inventário protegido e autenticação após recriação do container com o mesmo volume em ambas as arquiteturas.
- [x] Exportação e verificação da estrutura OCI dos dois TARs locais.
- [ ] Execução em host AMD64 nativo. O teste AMD64 local utilizou tradução na VM ARM64.
- [ ] Importação do TAR pelo RouterOS, persistência em USB e comparação de desempenho no RB5009.

| Plataforma | Tamanho local da imagem | TAR OCI | Amostra de memória | CPU na amostra |
|---|---:|---:|---:|---:|
| linux/arm64 | 5.903.025 bytes | 5.918.720 bytes | 2,344 MiB | 0,00% |
| linux/amd64 | 6.269.144 bytes | 6.285.312 bytes | 42,2 MiB | 0,00% |

Amostra obtida com `docker stats --no-stream` em instalação vazia, após autenticação e leitura do inventário. A medição AMD64 inclui os efeitos do ambiente de tradução. Esses números são de bancada virtual e não representam consumo em carga nem homologação.

| Arquivo local | SHA-256 |
|---|---|
| artifacts/jekitik-arm64.tar | `c5a024a29c9ac73a0c043095c93de5fbf1e480c1ea023a5a3ccbc6b587184f95` |
| artifacts/jekitik-amd64.tar | `3f6fea926d4a98c15a2164461ac383b392527914d38fbd5d4a4dbc59aee292fb` |

A auditoria npm encontrou zero alertas. Após atualizar Go para 1.26.11, o govulncheck apontou zero vulnerabilidades alcançáveis. O único alerta indireto identificado é específico de Windows em uma função não usada.
