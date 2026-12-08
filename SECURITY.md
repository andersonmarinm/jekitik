# Segurança

O código original do Jekitik é distribuído sob [GPL-3.0-only](LICENSE).

Primeiro acesso com token de instalação. A criação do administrador e a sessão inicial são registradas na mesma transação. Senhas usam PBKDF2-SHA256 com salt individual e 600 mil iterações. Sessões expiram em 12 horas, são revogadas ao sair e o SQLite guarda somente o hash do token. Mutações da API exigem JSON e origem compatível, e o cookie é HttpOnly, SameSite Strict e Secure em HTTPS.

O listener HTTP de desenvolvimento exige endereço de loopback. Fora do loopback o processo exige certificado e chave TLS. A integração RouterOS usa conta dedicada, validação TLS e não segue redirecionamentos. O ambiente de instalação deve proteger variáveis, chaves e arquivos em /data.

MFA, recuperação de conta, papéis adicionais, auditoria e gerenciamento de sessões estão na trilha de segurança e administração. A limitação inicial serializa autenticações e introduz espera após credenciais inválidas.

## Inventário e reporte

O inventário exige a sessão da conta administrativa. Alterações locais de identificação passam pela verificação de origem. A descoberta consulta apenas interfaces explicitamente incluídas e usa GET no RouterOS. Informações coletadas ficam no SQLite da instalação. Em um repositório público, use o canal privado de *Security Advisories* quando habilitado. Evite expor dados ou detalhes sensíveis em issues públicas.

## V3.5

O Dry Run exige sessão administrativa e checagem de origem nas mutações. Grava apenas no SQLite e recusa simular bloqueios para endereços protegidos. O Chrome de teste do CI roda em um runner efêmero para exercitar a aplicação local.
