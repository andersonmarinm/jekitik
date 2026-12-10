# V1.0 Beta2.1 — R20 — primeiro ciclo pré-RC1

Base R19: 727c81c16a59892400711030266ff0232877c317, OCI publicada nos dois canais. R20 apenas Beta.

## Implementado
- Assistente inicial pós-conexão HTTPS: selecionar ao menos uma interface; solicitar primeira coleta pelo coletor existente; confirmar resultado antes da Dashboard. Resultado parcial/falha exige confirmação explícita; não simula sucesso. Instalação existente com escopo selecionado não é obrigada a repetir o assistente. Marcador local persistido no SQLite, seleção alterada invalida resultado anterior durante assistente. Reinício preserva marcador e interfaces. Sem alteração de configuração RouterOS.
- API autenticada /api/inventory/setup GET/POST, controle de origem/CSRF existente; POST serializado, valida escopo e resultado de coleta iniciado após solicitação. A coleta ocorre pelo poller único e não pela requisição HTTP. Não habilita interface dinâmica.
- Dashboard: aviso de conexão ausente, monitoramento sem configuração, coleta em andamento, estado desconhecido, parcial, erro ou coleta concluída sem observações. Link Configurar interfaces; atualização periódica do inventário a cada 15s com aba visível, conserva última resposta válida em erro.
- Coleta parcial: aproveita registros positivos, mantém metadados anteriores quando faltam fontes e não marca ausentes offline. Endereços e SSIDs retidos podem ser históricos até a próxima coleta completa; a interface sinaliza parcial. Não cobre ainda todas as falhas de fontes Wi-Fi opcionais. Nenhum dispositivo artificial é criado.
- Mantém versão comercial e protocolo Beta2 de metadados para compatibilidade R17-R19; mudança de protocolo necessária antes de RC1. Sem mudança de DNS, WAN, sessão de produção, permissões ou volume.

## Verificação
TestInitialInventoryWizard: escopo vazio, início, rejeição de conclusão prematura, invalidação por alteração, coleta parcial, confirmação explícita, persistência após restart. TestPartialInventoryPreservesEvidence: endereços, SSID, Wi-Fi, hostname, fabricante e overrides preservados, nova presença aceita, sem falso offline na parcial e expiração normal na completa. Mock RouterOS TLS e SQLite real; não equivale a homologação física. Chromium: seleção, conclusão, aviso sem configuração, navegação, parcial e vazio, regressão R19. Build e testes Go locais aprovados conforme relatório do ciclo. CI obrigatório antes de OCI.

## Pendências
Aceite físico do novo assistente e transição do mesmo volume R19 -> R20. Evolução de diagnóstico por fonte, atualização efetiva por agente autorizado, backup integral/restore, histórico e confirmação pós-restart, cobertura DNS, auditoria, testes de carga e documentação. Matriz principal RC1-READINESS.md conserva critério de homologação. Nenhuma alteração no Munich.
