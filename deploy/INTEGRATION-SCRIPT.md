# Integração simplificada RouterOS — prévia de bancada

O objetivo é instalar pelo MikroTik Apps e executar um bloco no Terminal para ligar o portal ao RouterOS, sem copiar senhas entre telas. Esta primeira candidata **não foi executada em RouterOS físico**. Não use em um roteador de produção sem homologação.

## Passos

1. Em bancada RouterOS 7.26, importe a [definição individual de ensaio](apps/jekitik-integration-test.yaml) como um App novo, chamado `jekitik`. Não substitua um App existente nem reutilize seu volume. A imagem continua a V3.9 R1, sem alteração de código. Habilite o App e aguarde IP estável e inicialização.
2. Garanta que o `www-ssl` esteja ativo com certificado confiável, SAN correspondente ao hostname/IP utilizado, REST HTTPS habilitado, REST HTTP desabilitado, TLS moderno e acesso limitado à rede autorizada. Confira o firewall de entrada; não exponha o REST na WAN. Este script não altera serviços compartilhados, certificados, firewall ou NAT. Se usar CA privada, a montagem e a configuração de `JEKITIK_ROUTER_CA` exigem preparação manual; esta candidata pressupõe uma CA já confiável na imagem. Se a origem da conexão sofrer NAT, reavalie o IP antes de prosseguir.
3. Abra [jekitik-integrate.rsc](jekitik-integrate.rsc), revise e copie o bloco inteiro para o Terminal. Por padrão, `applyChanges=false`: a prévia apenas verifica os pré-requisitos. Se necessário, informe `routerHost` (nome DNS ou IPv4 no SAN do certificado) e `managedInterfaces` (lista de interfaces monitoradas separada por vírgulas). O padrão de host vem de Apps Settings. Não é seguro selecionar automaticamente todas as interfaces na V3.9.
4. Após revisar a prévia, altere `applyChanges` para `true` em sua cópia e execute em bancada. O script lê o secret `router_password` gerado pelo Apps sem imprimir seu valor, cria grupo e usuário exclusivos, limita a origem ao IPv4 do App /32, configura URL/usuário/caminho do secret no serviço portal e solicita o reinício apenas do App. O secret `bootstrap` permanece separado. Nenhuma senha é incluída no YAML público ou nas variáveis de ambiente.
5. No Jekitik, crie o administrador usando o token bootstrap e verifique o diagnóstico do RouterOS. Se não informou interfaces no script, selecione as redes desejadas nas Configurações. Confirme a coleta. A configuração aplicada não prova a comunicação TLS nem a autenticação até esse teste.

## Proteções e limitações

- Não sobrescreve conta, grupo ou overrides de ambiente existentes. Uma segunda execução após a configuração é recusada; não rotaciona senhas nem cria duplicatas.
- Preserva a porta HTTPS, certificado, volume, usuário de portal e regras existentes. Não habilita escrita REST, FastTrack, DNS ou Simple Queues.
- Exige o secret separado criado pela definição de ensaio e valida seu formato; formatos diferentes exigem revisão. Não usa o token bootstrap como senha REST.
- O bloco tenta compensar falhas síncronas de criação e configuração; não é uma transação do RouterOS e não comprova rollback após falhas assíncronas de inicialização. Acompanhe o estado do App e preserve backup.
- Se houver falha depois do reinício, restaure os overrides anteriores e reinicie somente o App; remova apenas a conta e o grupo criados por este ensaio após confirmar que não há dependências. Não remova o volume.
- A estabilidade do IP, a leitura do secret pelo UID 65532, a persistência das variáveis e o reinício via Apps exigem homologação. Não use a candidata para atualizar uma instalação existente. A instalação manual continua documentada no README.

## Critérios antes do aceite

Validar em RouterOS isolado: prévia sem mudanças, importação, segredo legível sem exposição, conta com apenas read/api/rest-api e origem restrita, TLS validado, leitura real do inventário, recusa de escrita, reinício/persistência, colisões de nomes, indisponibilidade de certificado, falha de configuração e rollback. Testar `/import file-name=jekitik-integrate.rsc verbose=yes dry-run` antes da execução. O dry-run verifica sintaxe, não a conectividade nem a segurança da topologia.

Referências: [Apps](https://manual.mikrotik.com/docs/containers/apps/), [REST API](https://manual.mikrotik.com/docs/developer-guides/rest-api/), [Scripting](https://manual.mikrotik.com/docs/developer-guides/scripting/).
