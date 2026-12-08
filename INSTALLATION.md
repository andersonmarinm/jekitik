# Instalação e empacotamento

## Novo fluxo de instalação pelo portal (em homologação)

> **Candidata V4.6 R1 disponível para testes:** imagem ARM64/AMD64 publicada e verificada no GHCR. O catálogo agora referencia essa candidata, com interface compacta, filtro por SSID e assistente de primeiro acesso. A instalação física via Apps, o script RouterOS e o fluxo TLS ainda precisam de homologação. A V3.9 R1 permanece disponível para rollback.

![Guia visual: instalar o App, criar administrador, gerar script personalizado, colar no terminal RouterOS, testar REST HTTPS e selecionar interfaces](docs/images/installation-flow.svg)

*Ilustração do fluxo pretendido; não é uma captura de uma instalação homologada. Os endereços e a saída do terminal são exemplos.*

1. Instale o JekiTik pelo MikroTik Apps ou pelo procedimento manual.
2. Abra o portal HTTPS, estabeleça confiança no certificado e crie o administrador com o token de instalação (secret `bootstrap` no Apps).
3. No primeiro acesso autenticado, o novo assistente **Conectar ao MikroTik** solicita a origem REST HTTPS (sem `/rest`), o IPv4 privado de origem do container e, se necessário, a CA em PEM.
4. Clique em **Gerar script**. O portal gera uma senha aleatória exclusiva e inclui a criação de `jekitik-read` e do usuário `jekitik` com acesso de leitura restrito à origem informada.
5. Copie o script real e cole no Terminal da RB que será monitorada. O script não habilita serviços compartilhados nem modifica o firewall. Confira antes o serviço `www-ssl`, o REST seguro, as origens permitidas e o certificado.
6. Volte ao portal e clique em **Testar e conectar**. Só após uma resposta REST autenticada com TLS válido a integração é confirmada. Selecione as interfaces monitoradas em Configurações.

O script contém uma credencial: não o compartilhe, não o publique e evite armazená-lo em histórico desprotegido. O arquivo local da senha é protegido por permissões `0600`; preserve o volume `/data` e proteja seus backups. A conta REST é independente do administrador e do token bootstrap. Instalações já configuradas externamente não têm suas credenciais substituídas.

[MikroTik Apps](MIKROTIK-APPS.md) · [Integração RouterOS](ROUTEROS-INTEGRATION.md)

## Instalação manual alternativa na V3.9 R1 (rollback)

Para a imagem anterior, siga a configuração manual da [REST API no README](README.md#configuração-obrigatória--rest-api-do-mikrotik). Os YAMLs estão em [deploy/apps](deploy/apps/); o teste de instalação e atualização pelo menu Apps ainda está pendente. O script externo experimental é uma alternativa de bancada, não o fluxo preferencial futuro.

## Imagem de teste V4.6 R1

- Imagem: `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r1`
- Digest do índice multiarch: `sha256:469e6bb991f733519b52fb492802a2b3fc210ec20de1b4a23c4df22e6abdb6d3`
- ARM64: `sha256:f7a2829e39aae085404fc615aace3c02b0dcde1910bde6539abfc216dbcd68a7`
- AMD64: `sha256:c1a73a6cf6511fa7ccc643c2218d8de4a1180aad6f5e3addab49c461f689d1c8`
- [Código-fonte exato da imagem](https://github.com/andersonmarinm/jekitik/tree/2553df63878c74f7f576f04b573d88e5ef27ce34) · [CI e publicação](https://github.com/andersonmarinm/jekitik/actions/runs/48163747968)
- Rollback: `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v3.9-r1` (índice `sha256:ed42e474e5cf6decd6c181f1b57495035a4e505ff46e86bd6cfbcb73ee1d006d`).

O catálogo personalizado [apps.yaml](deploy/apps/apps.yaml) e a definição [jekitik.yaml](deploy/apps/jekitik.yaml) apontam para a nova tag, com atualização automática desativada. A branch main conserva a documentação e o catálogo; o código consolidado desta imagem está em `release/v4.6-r1`. O YAML experimental `jekitik-integration-test.yaml` permanece legado e não é necessário para o novo assistente.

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
