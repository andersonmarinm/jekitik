# Precedência DNS — R12

Por consulta, avaliar domínio classificado pelo sufixo de catálogo mais longo. Considerar somente regras correspondentes ao nome, aplicativo ou categoria e ao IP autorizado. Entre regras de escopo, maior prefixo CIDR prevalece. No mesmo CIDR, se uma regra semanal corresponde e está no horário, regras temporais correspondentes prevalecem sobre estáticas. Dentro do conjunto selecionado: domínio exato, sufixo mais longo, aplicativo, categoria; allow prevalece em empate. Sem regra correspondente no escopo, considerar regras globais com mesma precedência de tipo. Sem regra: permitir. Uma regra allow de categoria não sobrepõe bloqueio mais específico de aplicativo. Um allow exato pode excepcionar bloqueio de aplicativo; aliases são avaliados independentemente, inclusive em cache. Não há política obrigatória separada nesta revisão. Horários são semanais, início inclusivo, fim exclusivo, meia-noite pertence ao dia de início até o fim do período. Fuso configurável. Revisar regras migradas da R11, que usava allow amplo como exceção global. Modo monitor aplica avaliação para informar would_block, mas não bloqueia.

## R13

Nenhuma alteração da precedência R12; políticas DNS por ID, perfis e listas externas não foram introduzidas.

## R14

Regras de categoria consideram todas as associações de listas ativas e categoria principal do catálogo. Demais precedências R12 mantidas. Exceção exata pode prevalecer; não há política de segurança obrigatória separada.
