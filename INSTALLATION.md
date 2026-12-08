# Instalação e empacotamento

## Build OCI

Em um ambiente com Docker Buildx, construa e exporte uma variante por vez.

```sh
docker buildx build --platform linux/arm64 -t jekitik:1.0-beta1 --output type=docker,dest=jekitik-arm64.tar .
docker buildx build --platform linux/amd64 -t jekitik:1.0-beta1 --output type=docker,dest=jekitik-amd64.tar .
```

O container exige JEKITIK_TLS_CERT e JEKITIK_TLS_KEY para escutar em 8443. Aponte para arquivos de certificado e chave no volume persistente. O UID/GID 65532 precisa escrever no diretório de estado e ler o material TLS. Restrinja o acesso à rede administrativa. Configure JEKITIK_SETUP_TOKEN com um valor aleatório de pelo menos 24 caracteres durante a instalação.

## Bancada RB5009

1. Execute [o inventário de leitura](deploy/preflight.rsc), registre resultados e exporte a configuração antes de alterar o equipamento.
2. Prepare volume USB EXT4 e confirme pacote, modo Container e arquitetura.
3. Planeje uma sub-rede não sobreposta para bridge-jekitik e veth-jekitik. Confirme gateway e comunicação de gerenciamento no plano de rede.
4. Importe a imagem ARM64, associe a VETH e monte o diretório de dados em /data. Mantenha o root dir do container separado do volume de dados.
5. Configure TLS e credenciais, inicialize manualmente, valide console e acesso HTTPS e teste a persistência. Configure início automático somente após a validação.
6. Para recriar ou remover a instância, preserve /data e remova somente os objetos dedicados após confirmar que nenhum outro serviço os utiliza.

A sequência de bancada precisa ser ensaiada em hardware. O script incluído apenas coleta inventário. Regras, automação de implantação e restauração pela interface estão pendentes.

[Documentação oficial de containers](https://help.mikrotik.com/docs/spaces/ROS/pages/84901929/Container)

## Teste local das imagens

Use `docker buildx build --platform linux/arm64 --load -t jekitik:dev .` em host ARM64 ou substitua a plataforma por `linux/amd64` em host AMD64. Rode `bash deploy/smoke-oci.sh jekitik:dev`. O teste usa um certificado, credenciais e volume descartáveis, verifica login após recriação e imprime tamanho da imagem e uma amostra de CPU e RAM.

O pipeline prepara a distribuição multiarch no GitHub Container Registry. A publicação é manual, restrita à branch padrão e depende da verificação das duas arquiteturas. O rótulo `1.0-beta1` identifica o build de desenvolvimento.

Na V3.6, defina a seleção inicial em `JEKITIK_MANAGED_INTERFACES`. Em Configurações, use Interfaces monitoradas para ajustar a coleta. Cada alteração é salva no banco do volume persistente e passa a valer na próxima coleta. Desabilitar uma interface preserva os registros existentes.

Para instalar no RouterOS, use `JEKITIK_SETUP_TOKEN_FILE` e `JEKITIK_ROUTER_PASSWORD_FILE` com caminhos em uma montagem dedicada somente leitura. Transfira os arquivos por canal autenticado. O RouterOS pode registrar o valor de variáveis de ambiente no histórico de configuração. Forneça somente os caminhos por esse mecanismo. Configure cada segredo por uma única origem.

## V3.9 R1

Para instalar o portal na tela inicial e estabelecer confiança no certificado, consulte o [guia PWA](PWA-GUIDE.md).
