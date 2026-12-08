# Plano de implementação

## Próximos ensaios após a instalação física da V3.9 R1

O portal e o inventário já funcionam no RB5009. A prioridade imediata é a instalação da PWA no iPad e o aceite visual pelo proprietário. O executor da Fase 3 requer uma bancada RouterOS independente para medir FastTrack e conexões estabelecidas, precedência, expiração sem o container, rollback e impacto sobre o encaminhamento. A agenda da Fase 4 permanece em simulação. As próximas entregas funcionais são DNS nativo, listas externas, banda e Dashboard com telemetria real. A instalação pelo menu Apps tem ensaio próprio.

1. Fundação — SQLite, autenticação inicial, navegação, temas, OCI e consulta de recursos.
2. Dispositivos — DHCP, ARP, IPv6, OUI e histórico de identidade.
3. Acesso — proteção administrativa, política desejada/aplicada e rollback.
4. Horários — calendário, escopos e recuperação após reinício.
5. DNS — UDP/TCP, categorias, diagnóstico e contingência.
6. Listas externas — formatos, catálogo, precedência, atualização atômica e rollback.
7. Banda — Simple Queues, deltas sem duplicação e validação do FastTrack.
8. Dashboard — indicadores reais, rankings DNS, gráficos e relatórios.
9. Administração — MFA, RBAC, auditoria, backup, retenção e PWA.
10. Homologação física e benchmarks progressivos no RB5009.

Avançar após testar as entregas da fase precedente.

## Estado atual

A validação local da fundação e o primeiro incremento de Dispositivos passaram em testes automatizados. O inventário de leitura já foi exercitado no RB5009 com interfaces selecionadas e preservação de histórico. A associação de rádios a VLANs monitoradas exige testes adicionais.

A publicação Beta1 usa GHCR. A distribuição futura pelo MikroTik Apps usa `jekitik.yaml` e `apps.yaml`, conforme o [plano de Apps](MIKROTIK-APPS.md). A validação inicial manual segue o [plano RB5009](RB5009-FIRST-INSTALL.md).

## V3.5

Fase 3 iniciada com prévia, períodos e histórico em Dry Run. O executor em memória reconcilia a lista IPv4/IPv6 do dispositivo e ensaia a reversão dos deltas.

Na Fase 3, o planejamento de conexões estabelecidas considera a origem anterior ao NAT, o vínculo com o dispositivo, a saída para internet, endereços protegidos e FastTrack. A validação usa conexões sintéticas. Restam a comprovação de precedência das regras, releitura de identidade antes de agir e auditoria das operações efetivas. A remoção de conexão estabelecida exige tratamento separado do rollback de regras, pois uma sessão TCP encerrada depende de reconexão pelos clientes.

O adaptador de bancada já reconcilia entradas próprias de address-list por família e dispositivo via REST, relê o estado e compensa falhas de escrita com resultado incerto. Os testes usam um servidor TLS local. Para habilitar um executor operacional ainda são necessários exclusão mútua por dispositivo, auditoria durável de cada mudança, validação de regras e FastTrack e homologação do tratamento de conexões. O portal físico usa exclusivamente o cliente de leitura.

O primeiro boot físico e os testes de persistência do portal foram concluídos na Beta1 R2. Medir o tempo interno de cada coleta, ampliar a matriz de versões e estudar correlação de registros de rádio com MACs já identificadas no escopo são próximos passos da homologação de inventário. A validação do catálogo Apps será uma etapa própria, incluindo revisão dos objetos de rede que o instalador cria.

A candidata V3.7 inclui o enriquecimento por rádio, métricas de sincronização e o executor isolado de bancada. A R1 foi instalada em ARM64 com backup validado e a proteção da chave gerenciada foi verificada no volume físico. O ensaio de bloqueio e a validação física do catálogo Apps são marcos separados.

## V3.8

Fase 3 em bancada de software: precedência, isolamento de fluxos, recuperação e prazo local no adaptador de listas. O aceite de encaminhamento ainda requer um RouterOS isolado com clientes LAN e WAN. Fase 4 disponível em simulação, com agenda persistente e recomputação da política prevista após reinício. A aplicação de horários no roteador depende do aceite do executor.

## V3.9 R1

O design mobile e a PWA são transversais às dez fases. Permanecem pendentes telemetria WAN, ranking DNS, listas externas e aplicação de banda.
