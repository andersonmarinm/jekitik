# Segurança

O código original do Jekitik é distribuído sob [GPL-3.0-only](LICENSE).

Primeiro acesso com token de instalação. A criação do administrador e a sessão inicial são registradas na mesma transação. Senhas usam PBKDF2-SHA256 com salt individual e 600 mil iterações. Sessões expiram em 12 horas, são revogadas ao sair e o SQLite guarda somente o hash do token. Mutações da API exigem JSON e origem compatível, e o cookie é HttpOnly, SameSite Strict e Secure em HTTPS.

O listener HTTP de desenvolvimento exige endereço de loopback. Fora do loopback o processo exige certificado e chave TLS. A integração RouterOS usa conta dedicada, validação TLS e não segue redirecionamentos. O ambiente de instalação deve proteger variáveis, chaves e arquivos em /data.

MFA, recuperação de conta, papéis adicionais, auditoria e gerenciamento de sessões estão na trilha de segurança e administração. A limitação inicial serializa autenticações e introduz espera após credenciais inválidas.

## Inventário e reporte

O inventário exige a sessão da conta administrativa. Alterações locais de identificação passam pela verificação de origem. A descoberta consulta apenas interfaces explicitamente incluídas e usa GET no RouterOS. Informações coletadas ficam no SQLite da instalação. Em um repositório público, use o canal privado de *Security Advisories* quando habilitado. Evite expor dados ou detalhes sensíveis em issues públicas.

## V3.5

O Dry Run exige sessão administrativa e checagem de origem nas mutações. Grava apenas no SQLite e recusa simular bloqueios para endereços protegidos. O Chrome de teste do CI roda em um runner efêmero para exercitar a aplicação local.

## Identidade TLS persistente

Ao definir `JEKITIK_TLS_HOST`, o processo não privilegiado gera um par ECDSA P-256 em um subdiretório privado de `JEKITIK_DATA`. A geração exige propriedade do diretório persistente pelo processo e ausência de escrita por grupo ou outros. O par aparece por renomeação de diretório, com chave 0600 e diretório 0700. Reutilizar o volume preserva a identidade. Distribua somente o certificado público e confira sua impressão digital em canal confiável.

Antes de migrar, valide a visão do kernel do container com `/jekitik tls-metadata <caminho-da-chave>` e um ensaio de abertura por outro UID em bancada. O comando informa metadados e tenta abrir o arquivo sem ler seu conteúdo. O administrador do host mantém acesso ao armazenamento. Quando o sistema de arquivos ou a separação entre identidades impedirem comprovar a proteção, termine TLS em um serviço dedicado com controle de chave comprovado e canal autenticado até a aplicação, sujeito a projeto e autorização próprios.

Para rotacionar, prepare um novo diretório protegido e um novo certificado, valide SAN, prazo e confiança nos clientes, troque o par em janela controlada e mantenha a referência anterior apenas conforme a política de revogação. A validade da identidade gerada é de três meses. A configuração por arquivos de certificado e chave continua disponível.

Em ensaio físico da R1, a aplicação criou uma identidade no volume persistente. O processo de diagnóstico, executado no namespace do container, confirmou a chave 0600 e o diretório 0700 pertencentes ao UID/GID da aplicação. A tentativa sob outro UID recebeu erro de permissão ao atravessar o diretório. A verificação cobre a identidade gerenciada ensaiada. O administrador do host continua com acesso privilegiado. O certificado público gerado tem validade de três meses; a renovação e a distribuição da confiança aos clientes são operações explícitas.

## Ciclo de vida TLS na V3.8

O diagnóstico autenticado verifica a validade da folha carregada pelo servidor ao abrir o painel e a cada hora enquanto estiver aberto. Exibe alerta nos últimos 30 dias. O download exporta exclusivamente esse certificado público. Para renovar a identidade gerenciada, preparar em bancada um novo par para o mesmo nome em volume privado, confirmar UID, modos e a negativa de leitura sob outro UID, distribuir a nova confiança e validar sua impressão digital. Em janela aprovada, parar somente o portal, substituir o diretório da identidade de forma atômica no mesmo volume e reiniciar. Confirmar o certificado servido e a persistência antes de retirar a confiança antiga. Reservar a identidade anterior com acesso restrito durante o rollback. Esse isolamento inclui usuários comuns dentro do container; administradores do host constituem uma fronteira de confiança distinta.

## V3.9 R1

A PWA usa cache de caminhos públicos selecionados e exclui as APIs autenticadas. Confiar na CA interna antes da instalação.

## R10 — segurança do resolvedor

O DNS inicia desativado. A escuta é em IP privado explícito, ACL RFC1918/ULA (loopback permitido para laboratório), encaminhadores aprovados, limites de 500 consultas/s agregadas e 32 operações simultâneas, 32 conexões por listener TCP/HTTP, timeout e limite UDP 1232. O aviso não contém autenticação administrativa, solicitações de credenciais ou scripts arbitrários. Não valida DNSSEC localmente (AD removido). Logs DNS contêm dados potencialmente sensíveis: acesso administrativo, limite de 20.000 eventos, 1–30 dias, expiração periódica e exclusão; backups exigem política própria. A fila pode descartar eventos sob carga e registra contador de descarte. A implantação física ainda deve validar isolamento, origem, disponibilidade, bind e firewall; não há promessa de bloqueio absoluto.

## R11 — privilégio mínimo de bind

O binário OCI recebe apenas CAP_NET_BIND_SERVICE no conjunto permitted; habilitação efetiva temporária na thread de bind, restauração imediata. Não amplia UID/GID, não exige privileged, NAT ou alterações globais do RouterOS. Sem capability, a tentativa ordinária retorna erro. O transporte da xattr e bounding set no RouterOS ainda precisam ser verificados. O CI exige threshold 1024 e bounding set mínimo. Diagnóstico autenticado e relatório sem segredos.

## R12

HTTPS 443 com capability mínima já usada na R11; sem root permanente, NAT adicional ou fallback silencioso. ACLs preservadas. Horário e escopos não criam resolução pública. Precedência revisada exige revisão de políticas existentes. Não há separação de políticas obrigatórias nesta entrega. Listas externas não implementadas.

## R13

Monitoramento WAN utiliza consultas fixas somente leitura. Configuração local autenticada e validação de origem. Sem alteração de rotas/firewall. Telemetria DNS continua privada e não fica no cache da PWA. Retenção WAN e limites de memória/armazenamento. Listas externas não implementadas.

## R14

HTTPS de listas com hostname público, pinning dos IPs resolvidos, TLS válido, sem proxy/redirect/query/credenciais, limites de tamanho/tempo e armazenamento. Recusas ACL agregadas em memória sem domínio; endpoints administrativos autenticados, política de origem preservada. Sem relaxar CSP. Teste completo de segurança e benchmark físico pendentes.
