# Instalação e atualização da PWA

## Evidência da instalação V3.9 R1

O manifesto e o worker da instalação ARM64 correspondem ao build publicado. A inspeção do Chrome encontrou 17 recursos no cache e nenhuma rota de API. Em bancada isolada, o navegador voltou ao login após expiração da sessão, exibiu a falha de diagnóstico com o portal ainda acessível, recuperou a sessão após reconexão e descartou o cache anterior ao aceitar a atualização. O ensaio de instalação no Safari está descrito em [Homologação mobile](MOBILE-HOMOLOGATION.md).

Abra o portal HTTPS na rede autorizada. Confira nome ou IP no certificado e impressão digital por um canal administrativo independente. Obtenha o certificado público no diagnóstico quando disponível. Para implantação gerenciada, prefira um certificado do portal emitido pela CA interna e distribua somente a raiz pública confiável.

- iPhone e iPad: instale o perfil da CA fornecido pelo administrador em Ajustes. Para uma raiz instalada manualmente, confira a confiança em Geral, Sobre, Certificados Confiáveis. No Safari, use Compartilhar, Adicionar à Tela de Início e Abrir como App Web quando oferecido.
- Android: instale a CA pública da organização no armazenamento de credenciais conforme o fabricante ou a política corporativa. No Chrome, use Instalar aplicativo em Configurações do Jekitik ou o menu do navegador.
- Desktop: em Chrome ou Edge, use a instalação oferecida pelo navegador no endereço HTTPS confiável.

O servidor aceita certificado e chave fornecidos pelo administrador por JEKITIK_TLS_CERT e JEKITIK_TLS_KEY. JEKITIK_TLS_HOST define o nome da identidade gerenciada. O nome precisa resolver internamente para o portal. A instalação não publica o endereço na internet.

O worker guarda somente a estrutura pública e arquivos estáticos autorizados no build. As chamadas à API seguem pela rede; as mutações não são enfileiradas. O aplicativo verifica a sessão periodicamente. A perda de contato oculta as telas administrativas e oferece reconexão. O navegador pode ocultar a diferença entre indisponibilidade de rede e falha de certificado. Uma nova versão instalada aguarda o comando Recarregar.

Consulte também as [instruções de confiança para certificados instalados manualmente no iOS e iPadOS](https://support.apple.com/en-us/102390).
