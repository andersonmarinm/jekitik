# Plano de testes

## Fundação

- Compilar a interface TypeScript/Vite e o binário Go com os assets incorporados.
- Testar instalação única, login, sessão, logout, rejeição de origem e persistência.
- Simular RouterOS HTTPS, testar respostas válidas, inválidas e estados de erro.
- Verificar build Linux ARM64 e AMD64. Testar imagem e volume em runtime OCI.
- Verificar telas de primeiro acesso e Dashboard em viewport desktop e móvel, nos três temas.

## Fases seguintes

Validar políticas, descoberta, DNS, listas, contadores, recuperação, backups e integração real conforme o checklist de homologação. Reproduzir as falhas em bancada antes de prosseguir para redes operacionais.

## Inventário

- Exercitar DHCP bound, ARP alcançável, IPv6, interface VLAN, estações Wi-Fi e ausência do pacote wireless.
- Confirmar escopo explícito por interface e validar a rejeição de certificados desconhecidos.
- Confirmar correlação IPv4/IPv6 por MAC, identificação OUI e ausência de atribuição OUI para MAC local.
- Exercitar coletas parciais, perda de comunicação, transição para offline e preservação das correções.
- Confirmar que inventário e edição exigem sessão e que a edição observa o controle de origem.
- Verificar cartões, tabela, filtros e ficha em desktop e celular.

O script `deploy/smoke-oci.sh` mede o tamanho local e uma amostra de CPU/RAM. Verifica TLS, criação do administrador, autenticação, inventário vazio e preservação da conta após recriar o container com o mesmo volume. Execute em runner nativo ARM64 e AMD64.

Na revisão V3.4, repetir a queda e recuperação do endpoint simulado, mudança de IPv4, conservação de IPv6, SSID e estabilidade do ID, da primeira observação e da edição manual. Ao migrar uma base antiga, conferir a indicação de que o primeiro registro disponível é estimado.

Para repetir a verificação da interface, compile o frontend e o executável, depois rode `node web/test/browser.mjs CAMINHO_DO_BINÁRIO` com Chrome instalado. O script usa um banco descartável e não carrega a configuração real de RouterOS.

## V3.5

A Fase 3 verifica autenticação, rejeição por CIDR protegido, IPv4/IPv6, expiração, reenvio com o mesmo ID, persistência após reabrir o banco e liberação em Dry Run. O Chrome verifica o histórico na ficha. Aplicação parcial, rollback e reconciliação seguem reservados aos testes do executor.
