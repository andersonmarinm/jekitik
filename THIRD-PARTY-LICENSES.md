# Dependências de terceiros

O código consome Go, modernc SQLite, React, TypeScript, Vite, Lucide e Inter. As versões resolvidas estão em go.mod, go.sum e web/package-lock.json. Antes de distribuir a imagem, reunir os avisos e textos de licença aplicáveis às dependências embarcadas e às fontes de domínios e marcas. A fundação não incorpora listas externas nem logos de aplicativos.

## Registro para publicação

| Item | Licença ou situação |
|---|---|
| Go | BSD de 3 cláusulas |
| React e Vite | MIT |
| TypeScript | Apache-2.0 |
| Lucide | ISC, com avisos MIT do Feather aplicáveis |
| Inter | SIL Open Font License 1.1 |
| modernc SQLite | BSD de 3 cláusulas para o módulo, com avisos separados para dependências |
| Marca JekiTik | Arte fornecida pelo proprietário. Definir termos de uso da marca antes da publicação |
| Logos de fabricantes e aplicativos | Sem inclusão nesta entrega. Revisar termos individualmente |
| MA-L/OUI | CSV opcional indicado pelo administrador. Disponibilidade pública não implica autorização de redistribuição |
| Listas externas | Sem inclusão nesta entrega. Revisar fonte, atribuição e condições de redistribuição nas próximas fases |

O código original do Jekitik usa GPL-3.0-only. As licenças permissivas aqui registradas mantêm suas atribuições, incluindo a Apache-2.0 do TypeScript, utilizada no build. A Inter mantém a OFL, separadamente. A tabela orienta a revisão. Os [avisos integrais](THIRD-PARTY-NOTICES.txt) das dependências incorporadas acompanham o código e a imagem. Revise a lista ao atualizar dependências.

Na V3.8, a resolução de dependências do binário inclui 11 módulos Go externos com avisos no arquivo de distribuição. Foram conferidos os quatro pacotes diretos de frontend embarcados e o scheduler do React. O banco de fusos horários é embutido via time/tzdata para funcionar na imagem scratch. O README de lib/time da distribuição Go identifica os dados IANA como de domínio público.

## V3.9 R1

A interface utiliza os ícones Lucide e a fonte Inter já distribuídos. As imagens de referência não são incorporadas ao produto.

## V4.6 R10

Resolvedor usa github.com/miekg/dns v1.1.74 (BSD 3-Clause) e golang.org/x/net v0.63.0 (BSD 3-Clause e PATENTS). Avisos integrais incluídos em THIRD-PARTY-NOTICES.txt e na imagem. Não incorpora novas listas de domínios externas ou logos de terceiros.
