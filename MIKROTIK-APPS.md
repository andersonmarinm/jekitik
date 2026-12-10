# MikroTik Apps

**Configuração manual REST legada:** a definição YAML não cria a conta REST nem configura automaticamente o leitor RouterOS. Crie `jekitik` no grupo dedicado `jekitik-read` (`read,api,rest-api`), escolha uma senha exclusiva e configure a URL HTTPS, o usuário e o arquivo de senha conforme o [passo a passo do README](README.md#configuração-obrigatória--rest-api-do-mikrotik). O segredo `bootstrap` serve apenas para criar o administrador do portal, não para autenticação REST. O catálogo inclui o pré-requisito no campo `descr` e em comentários YAML; comentários podem não aparecer no WinBox.

## Novo assistente de primeiro acesso (em homologação)

![Guia visual do novo fluxo de instalação JekiTik](docs/images/installation-flow.svg)

O fluxo preferencial após a homologação será criar o administrador no portal, gerar o script personalizado, executá-lo na RB e testar a conexão. Consulte o [manual de instalação](INSTALLATION.md#assistente-multiprotocolo--instalação-de-teste). A R10 publicada preserva o assistente multiprotocolo. A configuração REST manual permanece alternativa.

## Distribuição atual — V4.6 R10

- Imagem: `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r10`
- Índice OCI: `sha256:3453f05f08dd4f8bb050c48b3e356a667dc9d15f161c326ff9d48efe102faf38`
- ARM64: `sha256:763712f0702091fb5e52cb9e3d68d7ff9cfb810cbe4c964badd5e1c9a9370d3f`
- AMD64: `sha256:1b4cb53222a453ef4c273d4651d16db6dce1518685f4c9b514b339f28881332d`
- [Fonte exata da imagem](https://github.com/andersonmarinm/jekitik/tree/039b5667e30e8041582deb18a8803d814ff7c8a4) · [CI e publicação aprovados](https://github.com/andersonmarinm/jekitik/actions/runs/48299214607)
- [Catálogo](deploy/apps/apps.yaml) · [App individual](deploy/apps/jekitik.yaml) · [App de teste independente](deploy/apps/jekitik-v46-r10-test.yaml)
- Rollback: `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r9`, índice `sha256:dcbee43398ebd995eb49fefb047b4baaf37af3e1200e69e9ff1bf98222f698c8`.

O campo informativo `default-credentials: 'web setup'` indica configuração pelo portal; não é uma credencial. A documentação RouterOS 7.26 descreve esse campo como string informativa (normalmente username:password); o valor literal solicitado ainda requer ensaio físico. Não execute cleanup para atualizar; preserve /data e ambos os segredos, e valide a recuperação antes de substituir a instância.

DNS permanece em leitura de cache e Dry Run; nenhuma regra é aplicada ao roteador. A base OUI depende de arquivos locais fornecidos pelo administrador. Não confundir publicação OCI com homologação física.

## Assistente multiprotocolo — instalação de teste

**V4.6 R10 publicada — revisão técnica atual de JekiTik V1.0 Beta1.** Imagens ARM64/AMD64 verificadas no GHCR; homologação física ainda pendente. O catálogo principal aponta para R10; R9 permanece disponível para rollback. O servidor DNS inicia desativado. Para validar DNS, instale em bancada independente e preserve os volumes existentes.

1. Instale o App em bancada independente, com rede e volume próprios.
2. Abra o portal HTTPS, confira sua identidade e crie o administrador com o segredo bootstrap.
3. Confirme o IP privado do RouterOS e o IP de origem do container (sugeridos pelos placeholders do Apps), usuário dedicado e porta. O padrão para novas instalações é API nativa TCP 8728; o aceite de rede isolada começa desmarcado.
4. Use API sem TLS somente em segmento privado comprovadamente isolado, protegido por firewall, nunca na WAN. Para comunicação criptografada, escolha SSH, API-SSL ou REST HTTPS. Cada protocolo apresenta apenas seus campos pertinentes.
5. Gere o script personalizado de leitura ou selecione conta dedicada existente. O script verifica serviço, porta, origens permitidas e conflitos; não habilita serviços nem altera firewall. Execute no Terminal somente após a revisão administrativa.
6. Teste a conexão, valide as consultas, reinicie somente o container se solicitado e selecione as interfaces monitoradas.

Preserve /data, bootstrap e config-key. Credenciais são independentes da senha de administrador do portal; não compartilhe o script. Não mude automaticamente protocolos de instalações existentes.

O diagrama anterior em `docs/images/installation-flow.svg` representa o fluxo REST legado, não uma captura do assistente atual.

[Multiprotocolo](docs/R7-MULTIPROTOCOLO.md) · [DNS e simulação](DNS-POLICIES.md) · [Matriz R9](R9-IMPLEMENTATION.md)

## Situação após a atualização manual do RB5009

O catálogo e a definição individual conservam a imagem versionada e o PNG JekiTik de 192 px. O ensaio concluído usou importação de imagem ARM64 no container existente. Para validar o menu Apps, usar rede, endereço e volume próprios em bancada independente. Registrar instalação, ícone exibido, primeiro acesso, persistência, reinicialização, atualização, rollback e desinstalação.

O manual oficial consultado documenta Apps no RouterOS 7.26. Ele descreve um YAML por app e um catálogo personalizado como array de definições de apps. A pré-verificação física confirmou a presença do menu Apps. O formato importável ainda exige ensaio na versão instalada.

- `jekitik.yaml` será a definição importável do aplicativo. `apps.yaml` será o catálogo personalizado.
- Gerar ambos após verificar o registro público, digest multiarch, rede, persistência, portas, HTTPS e configuração DNS.
- Testar o YAML como app desabilitado antes de habilitar. Conferir VETH, bridge, encaminhamentos, regras geradas e o comportamento do proxy com o listener HTTPS do Jekitik.
- Validar instalação, atualização, persistência, rollback e remoção preservando backup. Manter a opção de instalação manual.
- A distribuição prevista é via catálogo personalizado, sem aprovação registrada no catálogo da MikroTik.

[Manual oficial do RouterOS Apps](https://manual.mikrotik.com/docs/containers/apps/)

## Pré-requisitos confirmados na Beta1 R2

| Parâmetro | Resultado do ensaio manual |
|---|---|
| Distribuição | Registro público, índice multiarch e manifesto ARM64 verificados por digest |
| Armazenamento | USB EXT4, raiz dedicada e montagem persistente em `/data`. SQLite preservou a conta e os dispositivos na recriação |
| Processo | Container não privilegiado. Usuário e grupo padrão da imagem `65532:65532` |
| Rede | VETH dedicada em bridge existente. Listener HTTPS na porta 8443 do endereço do container |
| TLS e integração | Certificado próprio, senha REST de leitura e token inicial em arquivos dedicados. Montagens sensíveis somente leitura |
| Partida | Autostart habilitado e consultado no RouterOS. Reinício e recriação testados no nível do container |

Parametrizar bridge, disco, endereçamento, certificados e resolução da origem REST no destino. Conferir o arquivo hosts materializado e o SNI usado pelo cliente. Retirar o token de instalação após o primeiro acesso.

Para gerar os YAMLs definitivos, ainda é preciso fechar os requisitos de DNS e testar o catálogo em bancada. Conferir os objetos que Apps gera, o proxy com o listener HTTPS próprio, a atualização e a remoção com backup. As referências de imagem estão em [Homologação](HOMOLOGATION.md).

## Definições de bancada V3.7

A [definição individual](deploy/apps/jekitik.yaml) e o [catálogo](deploy/apps/apps.yaml) usam rede LAN externa, volume nomeado, segredo de bootstrap em arquivo, TLS próprio e exposição de 8443 na VETH. Antes de habilitar, importar como app desabilitado em bancada separada, revisar a bridge resolvida, as permissões POSIX e os objetos gerados. Depois de aceitar o certificado, configurar o leitor REST e as interfaces no destino. Testar reinício, atualização, remoção e restauração do volume nessa bancada. A homologação física do menu Apps continua pendente. [Especificação oficial](https://manual.mikrotik.com/docs/containers/apps/)

## Revisão para a V3.8

O manual 7.26 documenta supported-archs arm64 e x86 (para o manifesto OCI linux/amd64), user no serviço, named volumes, secrets montados em /run/secrets, política unless-stopped e expose. A definição individual e o catálogo referenciam a mesma candidata. A rede LAN externa depende da bridge configurada em Apps; a substituição de [containerIP], a disponibilidade de 8443 na VETH e o autostart após reinício precisam de teste na versão alvo. O aceite inclui verificar que o segredo produzido tem ao menos 24 bytes, é legível pelo UID dedicado no primeiro acesso, que /data preserva propriedade adequada e que a recriação conserva o certificado. Reservar endereço e orçamento de RAM/disco próprios e registrar quaisquer objetos de firewall ou proxy gerados antes de habilitar. A instalação manual continua disponível. [Referência YAML do MikroTik Apps](https://manual.mikrotik.com/docs/containers/apps/)

## V3.9 R1

O catálogo de ensaio referencia a revisão V3.9 R1. A instalação pelo menu Apps permanece pendente de bancada independente.

## Integração por script — candidata de bancada

Consulte [o roteiro](deploy/INTEGRATION-SCRIPT.md), [o script](deploy/jekitik-integrate.rsc) e [a definição individual experimental](deploy/apps/jekitik-integration-test.yaml). O catálogo normal permanece inalterado operacionalmente. A candidata usa um segundo secret, exclusivo da API, e não reutiliza bootstrap. O ensaio físico está pendente.

## Candidata consolidada V4.6 R1

Reúne o assistente autenticado e a interface compacta. A publicação e a atualização do catálogo exigem validação do digest; a homologação no RouterOS permanece pendente.

## R7 — comunicação multiprotocolo (candidata)

Consulte o [manual de instalação, segurança e recuperação R7](docs/R7-MULTIPROTOCOLO.md). O REST é opcional; SSH recomendado, API nativa somente em rede isolada, API-SSL com TLS verificado. O [YAML universal R7](deploy/apps/jekitik-v46-r7-test.yaml) mantém a descrição comercial e depende de CI/publicação e homologação física. Preserve o volume e os segredos de bootstrap/config-key. Não modifique serviços ou contas existentes sem autorização.

## V4.6 R10 — portas DNS e aviso

O YAML independente [jekitik-v46-r10-test.yaml](deploy/apps/jekitik-v46-r10-test.yaml) mantém LAN externa, UID 65532, volume e segredos; usa expose para 8443/tcp, 53/tcp, 53/udp e 80/tcp. Não configura ports nem NAT de publicação. O resolver fica desativado até configuração autenticada. Use IP estável e ACL de clientes; o bind às portas baixas no RouterOS ainda requer teste físico. O esquema oficial RouterOS 7.26 distingue expose de ports e documenta o sufixo /udp: https://manual.mikrotik.com/docs/containers/apps/. O campo web setup é informativo e deve ser conferido no Apps. Preserve a instalação R9 existente e seus volumes até homologar a R10.

## R11 — capability específica

A candidata mantém UID 65532 e portas 53 UDP/TCP, 80 TCP e 8443 TCP. A imagem tenta transportar somente CAP_NET_BIND_SERVICE em xattr do executável; é obrigatório verificar preservação pelo importador RouterOS. Não usar privileged=yes, root permanente ou NAT como alternativa silenciosa. YAML de bancada separado; R10 preservada.

## R12 candidata

Portas 443 TCP, 53 TCP/UDP e 80 TCP. YAML universal de bancada separado. UID 65532 preservado, sem NAT adicional obrigatório. R10 catálogo preservado; capability e acesso 443 no RouterOS requerem homologação.

## R13

YAML universal de laboratório, portas padrão R12 e UID/GID 65532 preservados. Catálogo principal sem promoção automática.

## R14

YAML de homologação independente, portas e privilégios R13 preservados. Catálogo principal não promovido automaticamente.

## Candidata V1.0 Beta3 — V4.6 R24 (não publicada)

Veja R24-IMPLEMENTATION.md e R24-PENDING-TASKS.md. O YAML R24 em deploy/apps/jekitik-v46-r24-test.yaml é uma candidata local, não instalável até publicação. A versão comercial Beta3 preserva o contrato de atualização Beta2 por alias imutável, a ser verificado no GHCR; Stable e R23 não foram modificados.
