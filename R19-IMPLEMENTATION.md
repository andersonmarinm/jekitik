# V1.0 Beta2.1 — R19
Base R18 4f6c21a014d29c8cd242564d0257e37a158ad362.
- Logo IT Expert alinhada à esquerda no menu expandido, sem traços. Compacto preserva logo central pequena. Tema claro/escuro preservado. Logon mantém assinatura entre traços.
- Removidos atalhos Diagnóstico, Perfil e administração e Sobre o JekiTik do menu. Diagnóstico na Dashboard e logout do cabeçalho preservados.
- Sobre o JekiTik no final da Central de atualização, com versão, revisão, GPLv3 e link do projeto.
- Mantém versão comercial Beta2.1, protocolo de atualização compatível com R17/R18. Publicação nos dois canais expressamente autorizada. Primeiro pipeline 48459388684 falhou no teste visual Chrome e não publicou OCI; revisão do teste mede geometria renderizada e preserva os critérios de menu. Nenhuma alteração no motor DNS, WAN, credenciais, dados ou no Munich.
- Build e cinco testes de release aprovados; regressão Chromium aprovada com fixture de atualização futura. Verificações incluem ausência de traços no menu, preservação do logon e seção Sobre no final da página. Aceite físico e atualização assistida reais ainda pendentes.
