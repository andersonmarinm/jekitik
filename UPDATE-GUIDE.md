# Atualizações Stable e Beta

Stable = versão corrente aprovada para distribuição. Beta = desenvolvimento. Versão comercial inicial V1.0 Beta2, revisão R17. Na primeira publicação, ambos apontam para a mesma imagem de bootstrap após CI; homologação física ainda pendente. O default é Stable. Canal Stable não implica versão comercial final.

## Instalação
YAMLs deploy/apps/jekitik-stable.yaml e deploy/apps/jekitik-beta.yaml, ou YAML de bancada R17. Instalam tag imutável R17, auto-update false, com canal inicial distinto. Preferência do portal é persistida. Não instalar duas instâncias compartilhando volume. Para migrar de Beta1, preserve backup externo de /data, YAML, IP, certificados, segredos bootstrap/config-key, compatibilidade e espaço. Não use Cleanup/Remove para atualizar. Catálogo principal preservado até autorização.

## Publicação
1. Criar próxima revisão em branch separada, atualizar números e publicar tag imutável nova após CI ARM64/AMD64. O workflow R17 cria os dois aliases iniciais, exclusivamente se ausentes. No workflow seguinte, remover esse bootstrap e NÃO mover Stable no pipeline de desenvolvimento.
2. Após CI, conferência e autorização, mover alias beta para digest imutável aprovado (não rebuild). Exemplo: docker buildx imagetools create --tag ghcr.io/andersonmarinm/jekitik:beta ghcr.io/andersonmarinm/jekitik@sha256:<digest>. Confirmar igualdade do digest com tag imutável; se ferramenta produzir outro índice, interromper.
3. Executar python3 deploy/verify-beta2-channel.py --channel beta --revision <número> --commit <commit-real> --published <RFC3339-UTC> --note "Novidade: ..." --note "Correção: ..." e publicar JSON verificado em main/deploy/updates/beta.json. Notes deve listar alterações concretas da revisão; manter CHANGELOG.md atualizado no commit exato da imagem. O arquivo stable.json não muda. Promover Stable somente mediante aceite explícito, mover alias stable para digest aprovado e publicar stable.json com --channel stable. Manter dois manifestos e histórico Git; não sobrescrever tags imutáveis. Divergência durante publicação causa indisponibilidade da checagem, não instalação. Não é assinatura independente de releases: confiança no GitHub/GHCR e TLS.
4. Atualizar YAMLs de novas instalações do canal promovido para tag imutável correspondente, sem mudar o outro. O protocolo inicial aceita versões comerciais Beta2 na série 4.6; para futura mudança de série/versão, evoluir protocolo de metadados antes de anunciar a transição.

## Atualização assistida
Abra Atualizações / Nova versão disponível e selecione Stable ou Beta. Leia changelog da revisão anunciada abaixo do seletor; o link completo aponta ao commit da imagem. Confirme backup externo completo, janela e contingência DNS. Se canal oferecer revisão anterior, confirme também compatibilidade do volume. O botão prepara snapshot local SQLite e fornece imagem imutável selecionada. No WinBox/WebFig ou terminal, verifique instância real, edite somente services.portal.image no YAML existente preservando demais parâmetros e aplique Apps > Update; /app/update <app> repuxa imagem e reinicia. O portal não executa o comando no roteador. Antes da execução, verifique alvo, tag, backup e canal. Após restart, confira versão, configuração, histórico, TLS, DNS e WAN. Não use Cleanup/Remove. Se retorno incompatível, restaure backup compatível em instalação isolada, sem compartilhar volume. Rollback automatizado pendente.

Referência: https://manual.mikrotik.com/docs/containers/apps/#update-restart-and-stop-apps

## Candidata V1.0 Beta3 — V4.6 R24 (não publicada)

Veja R24-IMPLEMENTATION.md e R24-PENDING-TASKS.md. O YAML R24 em deploy/apps/jekitik-v46-r24-test.yaml é uma candidata local, não instalável até publicação. A versão comercial Beta3 preserva o contrato de atualização Beta2 por alias imutável, a ser verificado no GHCR; Stable e R23 não foram modificados.
