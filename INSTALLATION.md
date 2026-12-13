# Instalação e empacotamento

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

## Build OCI

Em um ambiente com Docker Buildx, construa e exporte uma variante por vez.

```sh
docker buildx build --platform linux/arm64 -t jekitik:1.0-beta1 --output type=docker,dest=jekitik-arm64.tar .
docker buildx build --platform linux/amd64 -t jekitik:1.0-beta1 --output type=docker,dest=jekitik-amd64.tar .
```

O container exige HTTPS para escutar em 8443. Use JEKITIK_TLS_CERT e JEKITIK_TLS_KEY, ou JEKITIK_TLS_HOST para a identidade TLS gerenciada (não combine os dois modos). Aponte para arquivos de certificado e chave no volume persistente. O UID/GID 65532 precisa escrever no diretório de estado e ler o material TLS. Restrinja o acesso à rede administrativa. Configure JEKITIK_SETUP_TOKEN com um valor aleatório de pelo menos 24 caracteres durante a instalação.

## Bancada RB5009

1. Execute [o inventário de leitura](deploy/preflight.rsc), registre resultados e exporte a configuração antes de alterar o equipamento.
2. Prepare volume USB EXT4 e confirme pacote, modo Container e arquitetura.
3. Planeje uma sub-rede não sobreposta para bridge-jekitik e veth-jekitik. Confirme gateway e comunicação de gerenciamento no plano de rede.
4. Importe a imagem ARM64, associe a VETH e monte o diretório de dados em /data. Mantenha o root dir do container separado do volume de dados.
5. Configure TLS e credenciais, inicialize manualmente, valide console e acesso HTTPS e teste a persistência. Configure início automático somente após a validação.
6. Para recriar ou remover a instância, preserve /data e remova somente os objetos dedicados após confirmar que nenhum outro serviço os utiliza.

A sequência de bancada precisa ser ensaiada em hardware. O script preflight.rsc apenas coleta inventário. Regras, automação de implantação e restauração pela interface estão pendentes.

[Documentação oficial de containers](https://help.mikrotik.com/docs/spaces/ROS/pages/84901929/Container)

## Teste local das imagens

Use `docker buildx build --platform linux/arm64 --load -t jekitik:dev .` em host ARM64 ou substitua a plataforma por `linux/amd64` em host AMD64. Rode `bash deploy/smoke-oci.sh jekitik:dev`. O teste usa um certificado, credenciais e volume descartáveis, verifica login após recriação e imprime tamanho da imagem e uma amostra de CPU e RAM.

O pipeline prepara a distribuição multiarch no GitHub Container Registry. A publicação é manual, restrita à branch padrão e depende da verificação das duas arquiteturas. O rótulo `1.0-beta1` identifica o build de desenvolvimento.

Na V3.6, defina a seleção inicial em `JEKITIK_MANAGED_INTERFACES`. Em Configurações, use Interfaces monitoradas para ajustar a coleta. Cada alteração é salva no banco do volume persistente e passa a valer na próxima coleta. Desabilitar uma interface preserva os registros existentes.

Para a configuração manual disponível na V3.9 R1, use `JEKITIK_SETUP_TOKEN_FILE` e `JEKITIK_ROUTER_PASSWORD_FILE` com caminhos em uma montagem dedicada somente leitura. Transfira os arquivos por canal autenticado. O RouterOS pode registrar o valor de variáveis de ambiente no histórico de configuração. Forneça somente os caminhos por esse mecanismo. Configure cada segredo por uma única origem.

## V3.9 R1

Para instalar o portal na tela inicial e estabelecer confiança no certificado, consulte o [guia PWA](PWA-GUIDE.md).

## R7 — comunicação multiprotocolo (candidata)

Consulte o [manual de instalação, segurança e recuperação R7](docs/R7-MULTIPROTOCOLO.md). O REST é opcional; SSH recomendado, API nativa somente em rede isolada, API-SSL com TLS verificado. O [YAML universal R7](deploy/apps/jekitik-v46-r7-test.yaml) mantém a descrição comercial e depende de CI/publicação e homologação física. Preserve o volume e os segredos de bootstrap/config-key. Não modifique serviços ou contas existentes sem autorização.

## Instalação de teste R10 — JekiTik DNS Server

Utilize [jekitik-v46-r10-test.yaml](deploy/apps/jekitik-v46-r10-test.yaml) somente após conferir publicação e digest. Instale em rede/volume próprios; IP do container deve ser estável. O YAML expõe 8443, 53 TCP/UDP e 80 TCP na rede do container, não cria mapeamentos de portas do roteador. Confira permissões de bind e ACL antes de entregar DNS a clientes. O RouterOS permanece gateway.

1. Acesse o portal HTTPS, crie o administrador e configure inventário como na R9.
2. Abra Filtro DNS → Servidor DNS → Serviço. Selecione Monitoramento. Informe CIDRs privados autorizados e servidores upstream em IP:porta, explicitamente. Não selecione DNS externo para clientes diretamente. Encaminhamento condicional: zona = IP:porta (por exemplo zona corporativa). Não aponte upstream para o próprio JekiTik nem para um gateway que encaminhe ao JekiTik.
3. Salve e confirme estado ativo. Configure manualmente apenas um cliente de laboratório e teste consultas A/AAAA por UDP/TCP, DNS corporativo e falhas. Confirme eventos no histórico.
4. Cadastre as políticas locais. Ative Filtragem ativa apenas após ensaio em monitoramento. Defina modo NXDOMAIN, REFUSED ou aviso HTTP. Políticas por CIDR usam IP observado, não identidade permanente; DHCP pode mudar IP.
5. Teste o aviso HTTP em domínio de laboratório controlado. HTTPS/HSTS pode não mostrar a página; não ignore erros TLS. Personalização textual disponível.
6. Opcional: Implantação DHCP → Consultar redes → selecionar apenas rede autorizada → gerar prévia e rollback. Nenhuma escrita automática. Verifique firewall, DNS interno, opções DHCP, IP estável, backup e contingência; submeta à aprovação. Não implante em AD sem validar SRV, registro dinâmico, zonas e autenticação.
7. Rollback: restaurar lista DNS anterior, renovar clientes de laboratório, verificar resolução e só então desativar serviço. Preserve volume e segredos; não suponha compatibilidade retroativa do DB sem backup.

Detalhes e limitações: [R10-IMPLEMENTATION.md](R10-IMPLEMENTATION.md).

## R11 publicada para homologação

A candidata corretiva R11 está publicada nas duas arquiteturas. O catálogo principal continua R10, conforme critério de homologação física. [YAML independente](deploy/apps/jekitik-v46-r11-test.yaml) · [Evidências, diagnóstico e digests](R11-IMPLEMENTATION.md). A R11 mantém as portas padrão e o UID/GID 65532; teste de capability no RouterOS permanece pendente. Não alterar DHCP até validar resolução e recuperação.

## R12 publicada para homologação

A candidata R12 com HTTPS 443 e filtragem DNS foi publicada nas duas arquiteturas. Catálogo principal permanece R10 até aceite físico. [YAML independente](deploy/apps/jekitik-v46-r12-test.yaml) · [Evidências, digests e pendências](R12-IMPLEMENTATION.md) · [Guia de filtragem](DNS-FILTERING-GUIDE.md). Preserve R11 e não altere DHCP antes de validar clientes de laboratório. Próxima revisão R13: tráfego WAN real e consultas por aplicativo na Dashboard.

## R13 publicada para homologação

A candidata R13 com Dashboard WAN e ranking DNS real foi publicada para ARM64 e AMD64. [YAML independente](deploy/apps/jekitik-v46-r13-test.yaml) · [Evidências e digests](R13-IMPLEMENTATION.md) · [Pendências](R13-PENDING-TASKS.md). Catálogo principal preservado até homologação e autorização. Preserve R12; teste WAN e DNS com clientes autorizados antes de alterar DHCP.

## R14 publicada para homologação

Candidata R14 com listas DNS externas, toggles e telemetria publicada para ARM64 e AMD64. [YAML independente](deploy/apps/jekitik-v46-r14-test.yaml) · [Evidências e digests](R14-IMPLEMENTATION.md) · [Pendências](R14-PENDING-TASKS.md). Catálogo principal preservado até homologação e autorização. Preserve R13; importe listas explicitamente e teste com clientes autorizados antes de alterar DHCP. Código-fonte exato na branch release/v4.6-r14; a main disponibiliza documentação e YAML de bancada, não é promoção do código.

## R15 e R16 publicadas para homologação

R15: Monitor de tráfego, gráfico centralizado e legenda clean. R16: interfaces monitoradas no topo, nome/comentário e demais recolhidas. [YAML R16](deploy/apps/jekitik-v46-r16-test.yaml) · [YAML R15](deploy/apps/jekitik-v46-r15-test.yaml) · [Evidências R16](R16-IMPLEMENTATION.md) · [Evidências R15](R15-IMPLEMENTATION.md). Ambas as arquiteturas conferidas. Instalações independentes com IP e volume próprios; catálogo principal preservado até autorização. A main disponibiliza documentação e YAMLs, sem promoção do código.

## V1.0 Beta2 — V4.6 R17 publicada para homologação

Publicada em 09/12/2026 22:43:57 BRT (10/12/2026 01:43:57 UTC). [CI 48449972277](https://github.com/andersonmarinm/jekitik/actions/runs/48449972277): verify, ARM64, AMD64 e publish aprovados. Fonte exata: `4e4133ee0fb8878d68e362dce09fe7eadf83881e`. Índice OCI verificado: `sha256:7aae16163d4f7d8648e06ff7b03613700bc762ffb845a66e87d9e9b27fcb7ac5`. Tags imutável R17, stable e beta apontam para o mesmo digest inicial. Verificação independente das duas arquiteturas, hashes, labels, UID/GID e portas concluída. Os manifestos [Stable](deploy/updates/stable.json) e [Beta](deploy/updates/beta.json) contêm notas reais da revisão. Próximas versões Beta não devem mover Stable sem aceite explícito. O canal Stable inicial não equivale a homologação física ou versão final. YAMLs independentes: [Stable](deploy/apps/jekitik-stable.yaml), [Beta](deploy/apps/jekitik-beta.yaml) e [R17 bancada](deploy/apps/jekitik-v46-r17-test.yaml). Use um canal por instalação, sem compartilhar volume entre instâncias. Catálogo principal preservado. Atualização assistida, não execução automática. Homologação física e migração/rollback ainda pendentes. Nenhuma configuração do Munich foi alterada.

## V1.0 Beta2.1 — V4.6 R18

Publicação nos canais Stable e Beta. Menu e logon com assinatura IT Expert; Atualizações abaixo de Configurações. Fonte: 4f6c21a014d29c8cd242564d0257e37a158ad362. OCI: sha256:e2660a7322ea863ec47aa38740aae3754bb3f49e11d0f3cf1bc4ab64da6eca05. YAMLs Stable/Beta e manifestos conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta2.1 — V4.6 R19

Publicação nos canais Stable e Beta, autorizada pelo administrador. Menu simplificado, Sobre o JekiTik em Atualização, logon preservado. Fonte: 727c81c16a59892400711030266ff0232877c317. OCI: sha256:0174ab534320016af91263bf6bfc3fd3bce8e09a87a1e8600d80827beb0d816a. YAMLs e manifestos conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta2.1 — V4.6 R20

Publicação exclusivamente Beta. Assistente de inventário, estados da Dashboard e coleta parcial segura. Stable R19 preservada. Fonte: 0c756074479539c8f9a20f69a133e7bb6f154942. OCI: sha256:d48e95417502b61b477b8a2ce7e1a54d64975c2439d358a4766ca4b7470436b5. YAML e manifesto Beta conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta2.1 — V4.6 R21

Publicação exclusivamente Beta. Bloqueio por aplicativo simplificado; detalhes recolhidos. Stable R19 preservada. Fonte: 1fca07a3f8d79390cb6736b072897435cf82a071. OCI: sha256:457469114ec17c70e84fb1897503ee264b6b55a578d73a7d850074456d6088c9. YAML e manifesto Beta conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta2.1 — V4.6 R22

Publicação exclusivamente Beta. Marca compacta JTik; filtro de aplicativos R21 preservado. Stable R19 preservada. Fonte: 1bb59f73d881e6aadf08bf857abfb239d350858e. OCI: sha256:61d55b4772231d45d9d0efd656ecdfc29a1fa7212617c100eb230700aa467134. YAML e manifesto Beta conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta2.1 — V4.6 R23

Publicação exclusivamente Beta. Liberação por domínio e Log DNS com ações diretas. Stable R19 preservada. Fonte: e6176fd35883937ba7253d331d54aa3afc7f9fb3. OCI: sha256:88e8dfe0e9ba4606e0afe0326ffe7ad67cf269f70e874c4743c8cd6ee32ddf0d. YAML e manifesto Beta conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta3 — V4.6 R24

Publicação exclusivamente Beta. Internacionalização e interface refinada; contrato de atualização compatível com R23. Stable R19 preservada. Fonte: 8e01148a3e0178cf186ff442c37d0f005fbbdc0f. OCI: sha256:f49d7aeb8c5db64fa3cd603d3363ad5edbd48eba37f5c61ab1d9a59251ef6413. YAML e manifesto Beta conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.

## V1.0 Beta3 — V4.6 R25

Publicação exclusivamente Beta. Correções DNS e interface; contrato de atualização compatível com R24. Stable R19 preservada. Fonte: 27fcc007e7b5518ec47e20001de97b3c17a83d2a. OCI: sha256:34337f9909821c618a479db476b73e8df0f777bca58680304db4924ee9aaadc1. YAML e manifesto Beta conferidos. Homologação física pendente. Catálogo principal e imagens anteriores preservados.
