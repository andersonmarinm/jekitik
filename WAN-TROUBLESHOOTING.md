# Diagnóstico de tráfego WAN

1. Abra Monitor de tráfego e confira a integração RouterOS. Se não houver lista WAN ou seleção automática segura, escolha manualmente as interfaces independentes. Não escolha PPPoE e seu pai físico simultaneamente, nem some bridge/bond com membros.
2. Confira os contadores no WinBox (somente leitura): /interface/print stats. Uma interface pode ter tráfego zero; a primeira amostra não é velocidade. São necessárias duas amostras válidas.
3. Se faltar contador, confira versão RouterOS e transporte. Se a consulta stats falhar, o painel sinaliza indisponibilidade em vez de zero. Não conceda permissões de escrita.
4. Depois de reset/reboot/falha, aguarde nova base. Históricos são consumo observado, não cobrança de operadora. Escolha o período e confira datas; 60 s/5 min usam memória, 1 h e períodos longos usam buckets persistidos e lote pendente.
5. Compare deltas independentes de dois instantes e o valor no JekiTik. Não reinicie produção ou zere contadores para testar. Capacidade nominal é configurada manualmente. QoS não implementado.
