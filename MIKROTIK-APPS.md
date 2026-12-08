# MikroTik Apps

**Configuração manual alternativa (V3.9 R1):** a definição YAML não cria a conta REST nem configura automaticamente o leitor RouterOS. Crie `jekitik` no grupo dedicado `jekitik-read` (`read,api,rest-api`), escolha uma senha exclusiva e configure a URL HTTPS, o usuário e o arquivo de senha conforme o [passo a passo do README](README.md#configuração-obrigatória--rest-api-do-mikrotik). O segredo `bootstrap` serve apenas para criar o administrador do portal, não para autenticação REST. O catálogo inclui o pré-requisito no campo `descr` e em comentários YAML; comentários podem não aparecer no WinBox.

## Novo assistente de primeiro acesso (em homologação)

![Guia visual do novo fluxo de instalação JekiTik](docs/images/installation-flow.svg)

O fluxo preferencial após a homologação será criar o administrador no portal, gerar o script personalizado, executá-lo na RB e testar a conexão. Consulte o [manual de instalação](INSTALLATION.md#novo-fluxo-de-instalação-pelo-portal-em-homologação). A candidata V4.6 R1 contém o assistente e já está publicada no catálogo para testes; a homologação física continua pendente. A configuração manual permanece disponível para rollback.

## Imagem de teste V4.6 R1

- Imagem: `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r1`
- Digest do índice multiarch: `sha256:469e6bb991f733519b52fb492802a2b3fc210ec20de1b4a23c4df22e6abdb6d3`
- ARM64: `sha256:f7a2829e39aae085404fc615aace3c02b0dcde1910bde6539abfc216dbcd68a7`
- AMD64: `sha256:c1a73a6cf6511fa7ccc643c2218d8de4a1180aad6f5e3addab49c461f689d1c8`
- [Código-fonte exato da imagem](https://github.com/andersonmarinm/jekitik/tree/2553df63878c74f7f576f04b573d88e5ef27ce34) · [CI e publicação](https://github.com/andersonmarinm/jekitik/actions/runs/48163747968)
- Rollback: `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v3.9-r1` (índice `sha256:ed42e474e5cf6decd6c181f1b57495035a4e505ff46e86bd6cfbcb73ee1d006d`).

O catálogo personalizado [apps.yaml](deploy/apps/apps.yaml) e a definição [jekitik.yaml](deploy/apps/jekitik.yaml) apontam para a nova tag, com atualização automática desativada. A branch main conserva a documentação e o catálogo; o código consolidado desta imagem está em `release/v4.6-r1`. O YAML experimental `jekitik-integration-test.yaml` permanece legado e não é necessário para o novo assistente.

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

O catálogo de ensaio anterior referenciava a revisão V3.9 R1. A instalação pelo menu Apps permanece pendente de bancada independente.

## Integração por script — candidata de bancada

Consulte [o roteiro](deploy/INTEGRATION-SCRIPT.md), [o script](deploy/jekitik-integrate.rsc) e [a definição individual experimental](deploy/apps/jekitik-integration-test.yaml). O catálogo normal permanece inalterado operacionalmente. A candidata usa um segundo secret, exclusivo da API, e não reutiliza bootstrap. O ensaio físico está pendente.
