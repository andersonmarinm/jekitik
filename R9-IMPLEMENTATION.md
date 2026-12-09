# JekiTik V4.6 R9 — Plano de execução e matriz de aceite

> **Estado:** revisão de trabalho, não homologada. **Versão comercial:** JekiTik V1.0 Beta1.  
> **Base:** `release/v4.6-r8`. Nenhuma imagem R9, digest ou homologação física foi comprovada nesta etapa.

## Critérios inegociáveis
- Preservar a descrição do catálogo **exatamente**: `descr: "Jekitik V1.0 Beta1 — inventário de rede"`.
- API nativa RouterOS (TCP 8728) selecionada por padrão **somente em novas configurações**; consentimento explícito e desmarcado para transporte sem TLS, restrito à LAN protegida.
- Preservar SSH, API-SSL e REST HTTPS, sem trocar automaticamente instalações existentes.
- Nenhuma modificação de firewall, NAT, DNS, DHCP, serviço RouterOS ou permissões de escrita sem aprovação específica.
- Nunca usar grupo `full`, credenciais fixas, endereços específicos do Munich ou publicar segredos.
- Preservar ThreatGuard, identificação manual, inventário CAPsMAN, HTTPS do portal, PWA, persistência e rollback.

## Etapa 0 — verificar R8
- [x] R8: CI 48285172028 aprovado; índice GHCR verificado sha256:21e2a7d60638c829487f41a6cf08572e3f083ceb9d46c6e41aa9e683c969afb4. ARM64 e AMD64 presentes.
- [x] API nativa e porta 8728 confirmadas em código e teste Chrome; aceite inicialmente desmarcado.
- [ ] Confirmar assinatura e compatibilidade de YAML, bem como `default-credentials: 'web setup'` na definição, se suportado pelo esquema MikroTik Apps.
- [ ] Corrigir README/INSTALLATION, hoje ainda ancorados em REST HTTPS.
- [ ] Registrar a situação física dos protocolos sem equiparar testes simulados a homologação.

## Etapa 1 — identificação de dispositivos
- [ ] Persistir separadamente identidade observada, classificação inferida, evidências e edição manual.
- [ ] Implementar OUI offline usando atribuições licenciadas IEEE MA-L/MA-M/MA-S, com normalização, integridade, atualização atômica e recuperação da base anterior.
- [ ] Registrar `fabricante da interface` separado da `marca comercial` do produto.
- [ ] Tratar MAC localmente administrado/aleatório sem vinculação automática de fabricante.
- [ ] Incorporar evidências passivas DHCP hostname, Client ID, Vendor Class, leases, ARP, IPv6 neighbors, SSID/VLAN/CAPsMAN e outras fontes somente quando disponíveis.
- [ ] Níveis: Confirmado, Provável, Desconhecido, Definido manualmente. Exibir justificativa e permitir restaurar a classificação automática.
- [ ] Ícones SVG por categoria, acessíveis, consistentes nos temas claro e escuro. Marcas/logos somente com licenças respeitadas.
- [ ] Exibir filtros por fabricante, categoria, SSID, VLAN, estado e desconhecidos em cartões, tabela e mobile.

## Etapa 2 — DNS com dados reais, sem bloqueio prematuro
- [ ] Entidades persistentes: `dns_sources`, `dns_observations`, `domains`, `applications`, `categories`, `dns_policies`, `dns_policy_rules`, `dns_exceptions`, `dns_change_audit`.
- [ ] Diferenciar observação de cache, evento de consulta, dispositivo atribuído, decisão permitida e bloqueio comprovado. **Cache não é contador de consultas.**
- [ ] Consultas por dispositivo somente quando houver evidência de origem; registrar indisponível quando não houver.
- [ ] Catálogo de aplicações por domínio/subdomínio, com prevenção de classificação incorreta em CDNs compartilhadas.
- [ ] Dashboard de origem/status/última coleta, ranking por quantidade de consultas quando mensurável, rosca por categoria, histórico e indicadores indisponíveis explícitos.
- [ ] Cadastro e simulador de políticas por categoria, aplicação e domínio; precedência de exceções documentada, com histórico e auditoria.
- [ ] Modo inicial exclusivamente `dry-run`; estados rascunho, pendente, aplicado, falhou. Nunca afirmar bloqueio efetivo a partir de regra só no banco.
- [ ] Estudar DNS Static, NXDOMAIN, Adlist, encaminhamento e resolvedor local com limites por RouterOS, hardware e redes IPv4/IPv6.
- [ ] Proteção de dados de consulta: acesso por perfil, retenção configurável, minimização, limpeza e backup.
- [ ] Bloqueios reais somente em laboratório autorizado, após snapshot, diff da configuração e rollback validado.

## Etapa 3 — regressões e homologação
- [ ] CAPsMAN: rádios dinâmicos usados na descoberta mas ocultos na seleção, comparação com Registration Tables de coleta contemporânea.
- [ ] WAN: séries de bytes e taxas; tratar reset, múltiplas WANs, lacunas e duplicações.
- [ ] TLS portal: SAN IP, persistência, Safari/Chrome/PWA e alterações de endereço.
- [ ] Comunicação API/SSH/API-SSL/REST: portas não padrão, falha e recuperação, segredos, migração e rollback.
- [ ] Performance com 50, 100, 250, 500 e 1000 dispositivos; listas DNS de tamanho variado.
- [ ] Homologar Munich (RB5009) e segundo equipamento apenas após verificação de identidade e aprovação para operações de escrita.

## Saídas de publicação da R9
- Código e testes aprovados em CI; build multiarch; OCI verificada no GHCR; digest do índice; YAML universal com `[networkRouterIP]`, `[containerIP]`, volumes e segredos persistentes.
- Atualizar README, CHANGELOG, INSTALLATION, manual MikroTik Apps, segurança, dispositivos, DNS e matriz de testes.
- **Não apontar YAML de instalação para tag R9 até que a tag OCI correspondente esteja publicada e o digest confirmado.**
- Não alterar produção nem declarar conclusão, homologação ou publicação sem resultados verificáveis.

## Incremento de código R9 — primeira entrega parcial

- API nativa e 8728 já constavam na branch auditada, com consentimento desmarcado; não alterados.
- OUI local fornecido pelo administrador: maior prefixo MA-S/MA-M/MA-L, rejeição de conflitos e MAC privado, evidência do titular da interface. Arquivos opcionais JEKITIK_OUI_CSV, JEKITIK_OUI_MAM_CSV, JEKITIK_OUI_MAS_CSV. Não distribui base IEEE sem validação de licença; atualização automática e normalização de marcas pendentes.
- Inventário: filtros fabricante/categoria/VLAN, novos ícones, modelo e observações manuais preservados; sem varredura adicional.
- DNS: coleta explícita do cache por transporte existente, snapshots SQLite limitados, classificação local, gráfico por categoria, ranking de aplicativos por domínios, políticas persistentes e Dry Run por domínio, sem bloqueio real. Ver DNS-POLICIES.md.
- A R9 ainda é parcial: CI, ensaio físico, publicação, YAML final, fontes DNS reais, listas externas e outras prioridades não estão concluídos. Publicação autorizada como revisão técnica atual pelo responsável do projeto. A promoção do catálogo depende da comprovação do registro OCI; homologação física continua pendente.

## Consolidação da R9

CI [48290280194](https://github.com/andersonmarinm/jekitik/actions/runs/48290280194): verificação, build e smoke test ARM64 e AMD64 aprovados. Publicação habilitada para esta revisão exclusiva, sem sobrescrever tags. A R9 é a revisão técnica atual designada pelo responsável, ainda sujeita à disponibilidade OCI e à homologação física. A versão comercial permanece V1.0 Beta1.
