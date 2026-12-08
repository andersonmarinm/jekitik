# Jekitik · Smart Network Control

![Logotipo JekiTik](web/src/assets/jekitik-logo.png)

**V1.0 Beta1 em desenvolvimento.** Painel de monitoramento e controle de rede para MikroTik RouterOS v7, com o RB5009 ARM64 como alvo prioritário. A versão atual inclui autenticação, diagnóstico por REST HTTPS e inventário persistente de dispositivos. A coleta consulta somente as interfaces configuradas.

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
