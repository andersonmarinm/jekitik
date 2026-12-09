# Jekitik · Smart Network Control

![Logotipo JekiTik](web/src/assets/jekitik-logo.png)

> **V4.6 R9 publicada e definida como revisão técnica atual de JekiTik V1.0 Beta1.** Imagem ARM64/AMD64 verificada no GHCR; homologação física ainda pendente. Instale em bancada independente e preserve os volumes existentes. O catálogo principal aponta para a R9; R8 permanece disponível para rollback.

**V1.0 Beta1 em desenvolvimento.** Painel de monitoramento e controle de rede para MikroTik RouterOS v7, com o RB5009 ARM64 como alvo prioritário. A R9 inclui autenticação, comunicação multiprotocolo, inventário persistente, coleta DNS de cache e simulação de políticas. A coleta consulta somente as interfaces configuradas.

## Distribuição atual — V4.6 R9

- Imagem: `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r9`
- Índice OCI: `sha256:dcbee43398ebd995eb49fefb047b4baaf37af3e1200e69e9ff1bf98222f698c8`
- ARM64: `sha256:271c1c4deafbb83c5e6394e5e28a7b9e94794c1e529b28a744d29acc108fe638`
- AMD64: `sha256:5a54b02fc4b43a351d044df31adb6aacc50983e218c0aef6ba37e87b076c3c5d`
- [Fonte exata da imagem](https://github.com/andersonmarinm/jekitik/tree/672993a1f306b8e3df990487078502151c778275) · [CI e publicação aprovados](https://github.com/andersonmarinm/jekitik/actions/runs/48291491165)
- [Catálogo](deploy/apps/apps.yaml) · [App individual](deploy/apps/jekitik.yaml) · [App de teste independente](deploy/apps/jekitik-v46-r9-test.yaml)
- Rollback: `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r8`, índice `sha256:21e2a7d60638c829487f41a6cf08572e3f083ceb9d46c6e41aa9e683c969afb4`.

O campo informativo `default-credentials: 'web setup'` indica configuração pelo portal; não é uma credencial. A documentação RouterOS 7.26 descreve esse campo como string informativa (normalmente username:password); o valor literal solicitado ainda requer ensaio físico. Não execute cleanup para atualizar; preserve /data e ambos os segredos, e valide a recuperação antes de substituir a instância.

DNS permanece em leitura de cache e Dry Run; nenhuma regra é aplicada ao roteador. A base OUI depende de arquivos locais fornecidos pelo administrador. Não confundir publicação OCI com homologação física.

## Servidor DNS filtrante — arquitetura oficial

O JekiTik também será um servidor DNS próprio para as redes selecionadas, com consultas diretas dos clientes, filtragem por política e página de aviso HTTP. A R9 publicada ainda oferece cache e simulação; a implementação real está prevista para R10. HTTPS pode impedir a exibição do aviso sem infraestrutura adicional de confiança TLS. Consulte [a decisão de arquitetura](DNS-SERVER-ARCHITECTURE.md).

## Assistente multiprotocolo — instalação de teste

**V4.6 R9 publicada e definida como revisão técnica atual de JekiTik V1.0 Beta1.** Imagem ARM64/AMD64 verificada no GHCR; homologação física ainda pendente. Instale em bancada independente e preserve os volumes existentes. O catálogo principal aponta para a R9; R8 permanece disponível para rollback.

1. Instale o App em bancada independente, com rede e volume próprios.
2. Abra o portal HTTPS, confira sua identidade e crie o administrador com o segredo bootstrap.
3. Confirme o IP privado do RouterOS e o IP de origem do container (sugeridos pelos placeholders do Apps), usuário dedicado e porta. O padrão para novas instalações é API nativa TCP 8728; o aceite de rede isolada começa desmarcado.
4. Use API sem TLS somente em segmento privado comprovadamente isolado, protegido por firewall, nunca na WAN. Para comunicação criptografada, escolha SSH, API-SSL ou REST HTTPS. Cada protocolo apresenta apenas seus campos pertinentes.
5. Gere o script personalizado de leitura ou selecione conta dedicada existente. O script verifica serviço, porta, origens permitidas e conflitos; não habilita serviços nem altera firewall. Execute no Terminal somente após a revisão administrativa.
6. Teste a conexão, valide as consultas, reinicie somente o container se solicitado e selecione as interfaces monitoradas.

Preserve /data, bootstrap e config-key. Credenciais são independentes da senha de administrador do portal; não compartilhe o script. Não mude automaticamente protocolos de instalações existentes.

O diagrama anterior em `docs/images/installation-flow.svg` representa o fluxo REST legado, não uma captura do assistente atual.

[Multiprotocolo](docs/R7-MULTIPROTOCOLO.md) · [DNS e simulação](DNS-POLICIES.md) · [Matriz R9](R9-IMPLEMENTATION.md)

## Alternativa experimental: script externo de bancada

Para instalações novas de teste via MikroTik Apps, está disponível o [script de integração](deploy/jekitik-integrate.rsc), acompanhado da [definição YAML de ensaio](deploy/apps/jekitik-integration-test.yaml) e do [passo a passo](deploy/INTEGRATION-SCRIPT.md). Ele prepara a conta REST e os parâmetros do container com um segredo exclusivo por instalação. A prévia é somente leitura por padrão. O ensaio físico está pendente; não substitua o App em produção. A configuração manual abaixo permanece válida.

<a id="configuração-obrigatória--rest-api-do-mikrotik"></a>

## Configuração manual REST API do MikroTik (legado)

A instalação do container, inclusive pelo menu **Apps**, não cria automaticamente a conta no RouterOS nem configura a conexão REST. Sem esta etapa, o portal pode abrir, mas não coleta o inventário.

| Parâmetro | Padrão recomendado |
| --- | --- |
| Usuário RouterOS | `jekitik` |
| Grupo dedicado | `jekitik-read` |
| Políticas | `read,api,rest-api` |
| Senha | Única por instalação, definida pelo administrador (não existe senha padrão universal) |
| Serviço | `www-ssl` (REST sobre HTTPS) |
| Porta REST | 443 por padrão do RouterOS, ou a porta HTTPS configurada no roteador |
| Origem permitida | IP do container Jekitik, preferencialmente /32 |

O nome `jekitik` é uma convenção de instalação, não um valor automaticamente preenchido no código atual. A senha da API é independente da senha de administrador do portal e do token de primeiro acesso.

### 1. Criar o usuário de leitura

No WinBox, use **System → Users → Groups** para criar um grupo exclusivo com as três políticas indicadas e **Users** para cadastrar o usuário. Não use o grupo read preexistente, que pode conceder permissões adicionais.

Exemplo para o Terminal do RouterOS. Substitua o IP de documentação pelo endereço real do container e o marcador de senha por uma senha forte e exclusiva antes de executar. Prefira preencher a senha pelo formulário do WinBox em uma sessão confiável para evitar registrá-la no histórico do terminal. Se o grupo ou usuário já existir, revise suas permissões em vez de recriá-lo.

```routeros
/user/group/add name=jekitik-read policy=read,api,rest-api
/user/add name=jekitik group=jekitik-read address=192.0.2.10/32 password="SUBSTITUA_POR_SENHA_UNICA"
```

Gere uma senha aleatória, por exemplo com `openssl rand -hex 24`, em sua estação administrativa. Guarde-a em local seguro. Não use o marcador acima como senha real e não reutilize a senha em outros roteadores.

### 2. Habilitar e verificar o REST HTTPS

Em **IP → Services**, confira `www-ssl`: habilitado, com certificado válido para o hostname/IP escolhido e TLS 1.2. Restrinja o serviço e o firewall de entrada às origens administrativas autorizadas e ao IP do container, preservando os acessos existentes. Não abra o REST na WAN. O serviço `api` na porta 8728 não precisa ser habilitado para usar REST HTTPS; a política `api` do grupo é necessária juntamente com `rest-api`. Na versão que disponibiliza `/ip/service/webserver`, confirme também `rest-secure=yes`. Consulte [REST API](https://manual.mikrotik.com/docs/developer-guides/rest-api/) e [User](https://manual.mikrotik.com/docs/authentication-authorization-accounting/user/).

Teste de uma origem autorizada (o curl solicita a senha interativamente; adapte o hostname à sua instalação):

```sh
curl --fail --user jekitik https://router.example.com/rest/system/resource
```

Para uma CA privada, acrescente `--cacert /caminho/ca-router.pem`. Não use `-k`. Uma resposta JSON de recursos confirma a leitura. Não altere a porta ou as origens permitidas de um serviço existente sem avaliar o impacto.

### 3. Configurar a integração no container

A versão V3.9 R1 lê estes parâmetros na inicialização, não em um assistente de configuração do portal:

```dotenv
JEKITIK_ROUTER_URL=https://router.example.com
JEKITIK_ROUTER_USER=jekitik
JEKITIK_ROUTER_PASSWORD_FILE=/run/secrets/router-password
# Se a CA do RouterOS for privada, monte o PEM e informe:
# JEKITIK_ROUTER_CA=/run/secrets/router-ca.pem
```

Adapte a URL à porta real do REST do RouterOS (não à porta do portal Jekitik). Use a origem HTTPS sem o sufixo /rest. A resolução DNS e o certificado devem corresponder ao endereço usado.

Em **Container → Mounts**, prepare uma montagem dedicada somente leitura com o arquivo da senha, acessível ao UID 65532; monte o arquivo no caminho informado acima (ou ajuste a variável ao caminho real). Se usar CA privada, monte também seu certificado público. Em **Container → Envs**, crie ou ajuste uma lista de ambiente e associe-a ao container Jekitik, preservando as variáveis, listas e montagens já existentes. Configure a URL, o usuário e o caminho do arquivo de senha juntos. Não grave a senha diretamente no YAML público ou no histórico do RouterOS. O código também aceita `JEKITIK_ROUTER_PASSWORD`, mas não configure esta variável em conjunto com `JEKITIK_ROUTER_PASSWORD_FILE`; o arquivo é o método recomendado.

Pare somente a instância Jekitik para ajustar sua configuração, preserve o volume /data e os secrets do primeiro acesso e reinicie-a após conferir os parâmetros. No portal, verifique o diagnóstico RouterOS e configure as interfaces monitoradas. Se a instalação for gerenciada por Apps, confira se as configurações complementares persistem após recriação ou atualização: essa homologação ainda está pendente na Beta1. Não pressuponha que o instalador as preserva automaticamente. Se necessário, siga a [instalação manual](INSTALLATION.md).

A conta de leitura não autoriza bloqueios, mudanças de firewall ou Simple Queues. A autenticação REST de escrita será tratada separadamente após homologação. Consulte [Integração RouterOS](ROUTEROS-INTEGRATION.md) e [MikroTik Apps](MIKROTIK-APPS.md) para detalhes.

## Executar localmente

Requisitos de desenvolvimento: Go 1.26.11 ou superior e Node.js 24 com npm.

```sh
npm --prefix web ci
npm --prefix web run build
go test ./...
```

Para usar o token no formulário, gere-o previamente e informe o valor ao processo e ao operador por um canal local confiável. Por exemplo:

```sh
export JEKITIK_SETUP_TOKEN="$(openssl rand -hex 24)"
printf '%s\n' "$JEKITIK_SETUP_TOKEN"
go run .
```

Abra http://127.0.0.1:8080. O SQLite fica em `data/`. Após criar o administrador, retire o token do ambiente na próxima inicialização. Para diagnóstico, configure as variáveis de [integração](ROUTEROS-INTEGRATION.md).

Veja [arquitetura](ARCHITECTURE.md), [instalação OCI](INSTALLATION.md), [fases](ROADMAP.md) e [homologação](HOMOLOGATION.md).


## Projeto público

O Jekitik é gratuito e seu código é licenciado sob [GNU GPLv3](LICENSE) (`GPL-3.0-only`). As dependências mantêm suas licenças próprias. Use [.env.example](.env.example) como referência de configuração e mantenha dados reais fora do repositório.

[Segurança](SECURITY.md) · [Contribuição](CONTRIBUTING.md) · [Licenças de terceiros](THIRD-PARTY-LICENSES.md) · [Compatibilidade](HOMOLOGATION.md)

## V3.5

O painel Controle de acesso registra decisões e expiração no histórico local da ficha do dispositivo. A prévia mostra endereços, objetos previstos e rollback. JEKITIK_PROTECTED_CIDRS aceita CIDRs separados por vírgula para recusar simulações de bloqueio de redes protegidas.

A imagem experimental multiarch está disponível como `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1`. Consulte os [digests e testes da imagem](HOMOLOGATION.md#resultado-do-ci-e-distribuição) e o [código-fonte correspondente](https://github.com/andersonmarinm/jekitik/tree/0475fc8ce6be97186277274e308e010c4e04d1c2). A homologação física permanece pendente.

## V3.9 R1

A interface inclui navegação mobile e instalação como PWA. Consulte [Instalação PWA](PWA-GUIDE.md) e [Homologação mobile](MOBILE-HOMOLOGATION.md).

## Candidata V4.6 R1 — revisão de teste

Esta branch reúne o assistente de primeiro acesso e a interface compacta com navegação por SSID. A publicação da imagem candidata depende da aprovação de todos os jobs CI e do ambiente ghcr-beta. O catálogo operacional permanece na V3.9 R1 até verificação do digest. Descoberta exclusivamente pela Registration Table, base OUI, gráficos reais e homologação física ainda estão pendentes.

## V4.6 R3 — URL REST sugerida no primeiro acesso

A revisão experimental R3 aceita `JEKITIK_DEFAULT_REST_URL` como sugestão inicial editável no assistente, **sem** configurar a conexão, criar usuário ou alterar serviços. A sugestão é entregue somente após login e não substitui uma conexão já ativa. Ausente ou inválida, mantém o campo inicial `https://`.

O [YAML experimental R3](deploy/apps/jekitik-v46-r3-test.yaml) usa `https://[networkRouterIP]` como sugestão padrão do Apps. Edite para a origem HTTPS que corresponde ao certificado real do roteador, incluindo a porta administrativa se diferente de 443; por exemplo `https://router.example.local:8443`. Não inclua `/rest`, credenciais, query ou fragmento. O endereço precisa resolver para IPv4 privado dentro do container; TLS, conta dedicada e validação real permanecem obrigatórios. Não use `JEKITIK_ROUTER_URL` apenas para preencher o assistente. O usuário pode alterar a sugestão sem que uma resposta assíncrona sobrescreva sua edição.

A imagem R3 tem tag independente `1.0.0-beta.1-v4.6-r3`; aguarde publicação GHCR e validação do digest. A instalação nativa e a conexão REST física permanecem sujeitas à homologação. Não substitua a versão em produção.

## V4.6 R4 — recuperação do assistente e conexão HTTPS por IP privado

Informe na URL REST o hostname que consta no certificado do roteador e a porta HTTPS administrativa real. Se o DNS aponta para a WAN, o campo opcional **IP privado de conexão** conecta diretamente ao endereço RFC1918 do roteador, mantendo Host/SNI e a verificação do certificado. Não é necessário modificar DNS global. O [YAML experimental R4](deploy/apps/jekitik-v46-r4-test.yaml) sugere a rede local por `[networkRouterIP]`; personalize `JEKITIK_DEFAULT_REST_URL` e `JEKITIK_DEFAULT_REST_IP` conforme o certificado e a rede. Nenhuma credencial é configurada automaticamente.

Para trocar o modo de configuração quando há uma tentativa pendente, clique em **Descartar tentativa pendente** e confirme. Apenas a configuração pendente local é removida; a conexão ativa, o banco e as contas RouterOS são preservados. Se um script já foi executado, a conta criada no roteador permanece e deve ser revisada antes de gerar outro. A geração recusa conta já existente, REST HTTP efetivamente acessível e API TCP sem TLS sem restrição de origem. Não altere serviços compartilhados sem autorização.

O certificado HTTPS do portal é independente do certificado REST do roteador. O portal gera seu próprio certificado para o IP do container; não use esse certificado para confiar no REST do roteador. A candidata R4 depende da aprovação do CI e da publicação OCI antes da instalação.

## R7 — comunicação multiprotocolo (candidata)

Consulte o [manual de instalação, segurança e recuperação R7](docs/R7-MULTIPROTOCOLO.md). O REST é opcional; SSH recomendado, API nativa somente em rede isolada, API-SSL com TLS verificado. O [YAML universal R7](deploy/apps/jekitik-v46-r7-test.yaml) mantém a descrição comercial e depende de CI/publicação e homologação física. Preserve o volume e os segredos de bootstrap/config-key. Não modifique serviços ou contas existentes sem autorização.

## V4.6 R10 — servidor DNS próprio (candidata de bancada)

A R10 implementa o resolvedor UDP/TCP 53, monitoramento, cache, encaminhamento condicional, políticas globais e por CIDR, página HTTP de aviso e histórico de consultas efetivamente recebidas. Serviço desativado por padrão. A R9 permanece no catálogo principal até promoção explicitamente autorizada. Consulte [implementação e limitações R10](R10-IMPLEMENTATION.md) e [manual de implantação](INSTALLATION.md). Não instale uma tag sem conferir publicação e digest.
