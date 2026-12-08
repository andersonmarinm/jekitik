# Homologação mobile

## Roteiro de aceite no iPad da instalação atualizada

1. Anotar modelo e versão do iPadOS. Na rede interna, abrir o portal no Safari e confirmar a confiança HTTPS. Resolver qualquer aviso de certificado antes do login.
2. Em Compartilhar, escolher Adicionar à Tela de Início e ativar Abrir como App Web quando oferecido. Conferir o nome, o ícone oficial e a abertura em janela própria.
3. Entrar e percorrer Dashboard, inventário, ficha, Acesso, Horários, DNS, banda e Configurações por toque. Conferir a busca com o teclado aberto, os botões da barra inferior e as margens nas duas orientações.
4. Alternar os temas e reabrir o aplicativo para verificar a sessão. Desconectar o iPad da rede, verificar a indisponibilidade do portal e das operações, reconectar e conferir os dados atuais.
5. Sair e tentar voltar à ficha ou recarregá-la. Registrar o resultado de cada etapa e o parecer visual em separado. Usar a prévia de acesso durante o ensaio.

As capturas da implantação em Chrome com viewport móvel estão disponíveis ao proprietário. O aceite de toque, instalação e modo standalone no iPad depende do ensaio nesse aparelho.

A matriz automatizada usa Chrome desktop e inventário sintético. O teste verifica o Dashboard em 320, 360, 390, 430, 768, 1024, 1366 e 1920 px, a ausência de rolagem horizontal nessa tela, o controle do worker e a ausência de URLs de API em Cache Storage. Com JEKITIK_TEST_EVIDENCE_DIR, o teste captura os módulos em temas claro e escuro a 390, 768 e 1366 px.

No iPad autorizado, verificar confiança no certificado, abrir no Safari, instalar, iniciar pelo ícone, autenticar, alternar orientação e temas e percorrer todos os módulos. Desligar a rede com uma ficha aberta e conferir o estado desconectado; reconectar e verificar a sessão. Testar logout, voltar no navegador e atualizar a PWA. Registrar separadamente modelo, versão, navegador e resultado. Repetir em iPhone, Android e Edge. O ensaio físico de acesso à internet depende de autorização própria. A comparação final das capturas com as três referências cabe ao proprietário.

A execução local confirmou desconexão, retorno da sessão ao reconectar e formulário de login após logout e recarga. A inspeção visual das capturas de dashboard escuro e DNS claro comparou hierarquia, navegação e densidade com as referências fornecidas. As telas de DNS e banda ainda usam estados indisponíveis. A aprovação visual final e a instalação da PWA no iPad continuam pendentes.

No Chrome desktop descartável, o protocolo de inspeção retornou uma lista vazia de erros de instalabilidade. Um ensaio com atualização do worker comprovou o aviso de nova versão, recarga explícita e exclusão do cache antigo. Também foi capturada a orientação horizontal 844 × 390 com eventos de toque emulados. A tentativa de instalar via protocolo do Chrome não comprovou a abertura standalone. O Safari desktop recusou a sessão de WebDriver porque a automação remota estava desabilitada. O aceite no Safari, Edge e dispositivos móveis permanece em aberto.
