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

## V3.7 · aceite e primeiro bloqueio

Conferir MAC normalizado, duas famílias de IP, mudança de IP, roaming, SSID ausente, registros auxiliares conflitantes e estações de fora do escopo. Comparar três coletas reais em modo leitura, o detalhamento dos endpoints e a retenção. Verificar cadastro manual, fabricante, confiança, pesquisa, filtros, cartões, tabela e ficha em viewport móvel. Reabrir a base após interrupção e validar configurações e auditoria.

O alvo do primeiro ensaio físico deve ser indicado pelo proprietário. Registrar privadamente ID, MAC, IPv4, IPv6, VLAN, interface de saída e estação administrativa protegida. Duração proposta de cinco minutos com acesso administrativo independente. Medir acesso inicial à internet nas duas famílias e manter um dispositivo de controle. Propor somente entradas próprias em JEKITIK-BLOCKED e um bloqueio seletivo em forward, antes de permissões de conexões estabelecidas e FastTrack, limitado à saída WAN. Revisar a precedência existente nas duas famílias e afastar tráfego local e administrativo.

Após autorização específica, testar conexões novas e estabelecidas, IPv4 e IPv6, isolamento da LAN e continuidade do dispositivo de controle. Revalidar a propriedade do endereço, direção anterior ao NAT e WAN de cada fluxo imediatamente antes da intervenção. Encerrar apenas fluxos confirmados. Testar liberação, expiração e rollback independente, conferir as listas e a auditoria. Uma sessão TCP encerrada depende de nova conexão do cliente. Medir throughput, CPU e latência antes, durante e depois com carga repetível em bancada.

## V3.8

Executar a sequência de 130 coletas simuladas com falha HTTP no início e após a população do inventário. Conferir recuperação, retenção e estado online durante a falha. Testar virada da meia-noite, conflito com exceção, grupo, histórico e prévia após reentrar em Horários. Em CHR isolado usar cliente-alvo, cliente de controle, destino LAN e destino WAN; medir a mesma carga com e sem FastTrack, conexões novas/estabelecidas, NAT e fluxos das duas famílias. Registrar CPU, taxa de encaminhamento e latência. Validar expiração no RouterOS com Jekitik parado e retorno da API, conferindo a propriedade de todos os objetos. A ausência de endereço IPv6 utilizável no alvo permite aceite somente IPv4. O plano privado identifica o único dispositivo autorizado para proposta; o ensaio físico ainda exige autorização separada.

Para o aceite de encaminhamento, usar duas redes virtuais sem ligação à produção. Manter na LAN um cliente-alvo, um segundo cliente de controle e um serviço local. Na WAN colocar um servidor de teste com IPv4 e IPv6; seu tráfego reproduz a saída de internet sem depender de um destino público. Confirmar primeiro que passam conexões TCP e UDP, que o NAT IPv4 é observável e que a conexão de referência tem a marca FastTrack quando habilitado. Registrar também o cenário sem FastTrack. Usar contadores do roteador e medições nos clientes; Torch e sniffer podem desativar FastTrack durante a medição. Para cada cenário, repetir a mesma duração, número de fluxos e volume de tráfego. Registrar perdas, vazão e CPU junto à licença da CHR e ao número de vCPUs. A edição gratuita limita a saída por interface a 1 Mbit/s. Uma amostra no limite da licença serve para funcionalidade e não caracteriza a capacidade máxima do RB5009. [FastTrack e connection tracking](https://manual.mikrotik.com/docs/firewall-and-quality-of-service/connection-tracking/) · [Limites de licença CHR](https://manual.mikrotik.com/docs/getting-started/routeros-licensing/chr/chr-licensing/)

## V3.9 R1

Executar o teste Chrome com evidências e seguir a [matriz mobile](MOBILE-HOMOLOGATION.md).
