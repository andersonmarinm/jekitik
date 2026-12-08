# Integração RouterOS

**Pré-requisito de toda instalação:** criar o usuário REST dedicado `jekitik`, no grupo `jekitik-read` com `read,api,rest-api`, senha única por roteador e acesso HTTPS restrito ao IP do container. O procedimento completo, incluindo variáveis e teste de leitura, está no [README](README.md#configuração-obrigatória--rest-api-do-mikrotik). Não existe senha padrão universal. O nome do usuário deve ser configurado explicitamente no container.

A fundação usa GET /rest/system/resource com usuário dedicado de leitura, REST seguro e certificado confiável. Configure JEKITIK_ROUTER_URL, JEKITIK_ROUTER_USER e JEKITIK_ROUTER_PASSWORD. Para autoridade privada, use JEKITIK_ROUTER_CA com caminho para o PEM. As credenciais são fornecidas ao processo e redirecionamentos são recusados.

A próxima fase consultará DHCP, ARP e vizinhança IPv6. Para fases de escrita, implementar prévia, backup, gerenciamento por objetos próprios, teste de conectividade e rollback. Preservar regras existentes e acesso administrativo. Políticas com impacto operacional exigem autorização no ambiente de implantação.

[Documentação oficial REST](https://help.mikrotik.com/docs/spaces/ROS/pages/47579162/REST%20API)

## Inventário de dispositivos

Configure `JEKITIK_MANAGED_INTERFACES` como uma lista separada por vírgulas dos nomes exatos das interfaces RouterOS que pertencem à rede gerenciada. A coleta ocorre ao iniciar e a cada minuto. DHCP ativa é associada à interface do servidor. ARP e vizinhança IPv6 usam registros observados como alcançáveis e Wi-Fi usa estações registradas. Consulte também as interfaces VLAN para identificar seus IDs. As duas implementações de Wi-Fi são opcionais. Equipamentos com bridge VLAN filtering, Wi-Fi gerenciado por outro equipamento ou referências por porta precisam de ensaio de topologia.

MAC é a chave dentro desta instalação dedicada a um roteador. IPs são atualizados ao observar o mesmo MAC. MACs localmente administrados não recebem atribuição de fabricante pela OUI, e rotações podem gerar registros separados. Depois de três minutos sem evidência, uma coleta completa marca a entrada offline. Coletas parciais ou falhas mantêm o último estado conhecido. Um lease DHCP ativo indica concessão válida e pode permanecer bound com o cliente ausente. O indicador online representa a última evidência disponível.

Opcionalmente, aponte `JEKITIK_OUI_CSV` para o CSV MA-L obtido pelo administrador, com colunas `Assignment` e `Organization Name`. O produto não inclui a base. OUI indica a entidade registrada. A inferência por nomes de host e por OUI é provável. Correções manuais persistem separadas das observações.

[Manual DHCP Server](https://manual.mikrotik.com/docs/network-management/dhcp/server/) · [Manual Wi-Fi](https://manual.mikrotik.com/docs/wireless/wifi/) · [IEEE Registration Authority](https://standards.ieee.org/products-programs/regauth/)

A API do Jekitik fornece ID interno persistente separado de MAC e IP. A primeira observação é preservada. Em bases anteriores à V3.4, a migração usa a última evidência previamente registrada como estimativa e a interface identifica essa limitação. A descoberta captura o SSID quando o registro Wi‑Fi o fornece.

## V3.5

O Dry Run projeta JEKITIK-MANAGED, JEKITIK-BLOCKED, JEKITIK-PROTECTED e JEKITIK-FORWARD. O futuro executor deve revalidar MAC/IP, WANs e proteção administrativa, preservar tráfego local, verificar FastTrack e conexões existentes e confirmar separadamente IPv4 e IPv6. O rollback deverá restaurar exclusivamente objetos próprios previamente inventariados.

A candidata consulta registros de WiFi, Wireless legado e CAPsMAN por capacidades disponíveis. O mesmo ciclo combina o MAC das estações com observações DHCP, ARP e ND das interfaces selecionadas. Dados do rádio são opcionais e a ficha informa o instante da observação. A interface do rádio não amplia o escopo do inventário. O diagnóstico identifica consultas indisponíveis e timeouts separadamente.

## Operações de bancada da V3.8

O inventário usa a conta dedicada somente leitura. Para um futuro ensaio de escrita, criar outra conta, restringir a origem à máquina de teste, exigir HTTPS validado e ensaiar o grupo mínimo candidato com as políticas rest-api, read e write. Determinar na versão ensaiada se cada GET, PUT e DELETE de listas funciona e registrar recusas de operações fora do escopo. As políticas RouterOS concedem capacidades por grupo e não isolam uma única lista. O adaptador fixa a origem HTTPS, as duas rotas de listas, o nome da lista e a identificação do proprietário; valida IDs de registros antes da remoção e recusa redirecionamentos. A conta de escrita não é carregada pelo portal operacional. [Manual de contas RouterOS](https://manual.mikrotik.com/docs/authentication-authorization-accounting/user/)

## V3.9 R1

A revisão visual usa o inventário existente. O ambiente operacional mantém a conta REST de leitura.
