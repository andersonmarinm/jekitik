# Jekitik · Smart Network Control

![Logotipo JekiTik](web/src/assets/jekitik-logo.png)

> **V4.6 R10 publicada — revisão técnica atual de JekiTik V1.0 Beta1.** Imagens ARM64/AMD64 verificadas no GHCR; homologação física ainda pendente. O catálogo principal aponta para R10; R9 permanece disponível para rollback. O servidor DNS inicia desativado. Para validar DNS, instale em bancada independente e preserve os volumes existentes.

**V1.0 Beta1 em desenvolvimento.** Painel de monitoramento e controle de rede para MikroTik RouterOS v7, com o RB5009 ARM64 como alvo prioritário. A R10 inclui autenticação, comunicação multiprotocolo, inventário persistente, resolvedor DNS próprio, cache, filtragem por domínio e CIDR, histórico real e página de aviso HTTP. A coleta consulta somente as interfaces configuradas.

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

## Servidor DNS filtrante — arquitetura oficial

O JekiTik R10 também é um servidor DNS próprio para redes selecionadas, com consultas diretas dos clientes, filtragem por política e página de aviso HTTP. O serviço inicia desativado e foi validado em laboratório de software; a implantação física permanece pendente. HTTPS pode impedir a exibição do aviso sem infraestrutura adicional de confiança TLS. Consulte [a decisão de arquitetura](DNS-SERVER-ARCHITECTURE.md).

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

A R10 implementa o resolvedor UDP/TCP 53, monitoramento, cache, encaminhamento condicional, políticas globais e por CIDR, página HTTP de aviso e histórico de consultas efetivamente recebidas. Serviço desativado por padrão. A R10 está no catálogo principal; a R9 permanece disponível para recuperação. Consulte [implementação e limitações R10](R10-IMPLEMENTATION.md) e [manual de implantação](INSTALLATION.md). Publicação e digest conferidos. Homologação física ainda pendente.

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
