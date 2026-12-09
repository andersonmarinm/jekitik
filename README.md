# Jekitik · Smart Network Control

![Logotipo JekiTik](web/src/assets/jekitik-logo.png)

> **Revisão técnica atual designada: V4.6 R9 — JekiTik V1.0 Beta1.** Código consolidado em [release/v4.6-r9](https://github.com/andersonmarinm/jekitik/tree/release/v4.6-r9). A publicação da imagem multiarch está sendo executada no [GitHub Actions](https://github.com/andersonmarinm/jekitik/actions/runs/48291491165). A R8 permanece preservada para recuperação. O catálogo principal abaixo ainda referencia a distribuição anterior; só será promovido após confirmação independente do digest R9. A homologação física da R9 permanece pendente.

A R9 reúne o assistente multiprotocolo com API nativa TCP 8728 como padrão para novas instalações (somente rede isolada com aceite explícito), identificação por prefixos IEEE MA-L/MA-M/MA-S e fundação DNS: leitura de cache, classificação, histórico local e simulação de políticas. Não executa bloqueios DNS reais. Consulte a [matriz R9](https://github.com/andersonmarinm/jekitik/blob/release/v4.6-r9/R9-IMPLEMENTATION.md) e o [manual atualizado](https://github.com/andersonmarinm/jekitik/blob/release/v4.6-r9/INSTALLATION.md).

A seção a seguir descreve o fluxo REST legado do catálogo atualmente distribuído, não o novo assistente da R9.


**V1.0 Beta1 em desenvolvimento.** Painel de monitoramento e controle de rede para MikroTik RouterOS v7, com o RB5009 ARM64 como alvo prioritário. A versão atual inclui autenticação, diagnóstico por REST HTTPS e inventário persistente de dispositivos. A coleta consulta somente as interfaces configuradas.

## Guia visual — instalação e primeiro acesso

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

[Manual de instalação completo](INSTALLATION.md) · [MikroTik Apps](MIKROTIK-APPS.md) · [Integração RouterOS](ROUTEROS-INTEGRATION.md)

## Imagem de teste V4.6 R1

- Imagem: `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v4.6-r1`
- Digest do índice multiarch: `sha256:469e6bb991f733519b52fb492802a2b3fc210ec20de1b4a23c4df22e6abdb6d3`
- ARM64: `sha256:f7a2829e39aae085404fc615aace3c02b0dcde1910bde6539abfc216dbcd68a7`
- AMD64: `sha256:c1a73a6cf6511fa7ccc643c2218d8de4a1180aad6f5e3addab49c461f689d1c8`
- [Código-fonte exato da imagem](https://github.com/andersonmarinm/jekitik/tree/2553df63878c74f7f576f04b573d88e5ef27ce34) · [CI e publicação](https://github.com/andersonmarinm/jekitik/actions/runs/48163747968)
- Rollback: `ghcr.io/andersonmarinm/jekitik:1.0.0-beta.1-v3.9-r1` (índice `sha256:ed42e474e5cf6decd6c181f1b57495035a4e505ff46e86bd6cfbcb73ee1d006d`).

O catálogo personalizado [apps.yaml](deploy/apps/apps.yaml) e a definição [jekitik.yaml](deploy/apps/jekitik.yaml) apontam para a nova tag, com atualização automática desativada. A branch main conserva a documentação e o catálogo; o código consolidado desta imagem está em `release/v4.6-r1`. O YAML experimental `jekitik-integration-test.yaml` permanece legado e não é necessário para o novo assistente.

## Alternativa experimental: script externo de bancada (legado)

Para instalações novas de teste via MikroTik Apps, está disponível o [script de integração](deploy/jekitik-integrate.rsc), acompanhado da [definição YAML de ensaio](deploy/apps/jekitik-integration-test.yaml) e do [passo a passo](deploy/INTEGRATION-SCRIPT.md). Ele prepara a conta REST e os parâmetros do container com um segredo exclusivo por instalação. A prévia é somente leitura por padrão. O ensaio físico está pendente; não substitua o App em produção. A configuração manual abaixo permanece válida.

## Configuração obrigatória — REST API do MikroTik

Na V4.6 R1, o assistente gera a conta e a credencial e configura a conexão após o teste. As instruções manuais a seguir se destinam à V3.9 R1 ou à configuração externa deliberada.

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
