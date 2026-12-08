# Arquitetura do Jekitik V1.0 Beta1

Um processo Go serve a API e o frontend React compilado. A imagem OCI usa /data para SQLite em WAL e para os arquivos persistentes. O navegador acessa a interface na mesma origem da API. A integração inicial consulta o RouterOS por REST sobre HTTPS, com verificação do certificado. Os componentes de DNS, coleta, agendamento e reconciliação serão incorporados ao mesmo processo em suas fases respectivas.

## Modelo de dados

| Entidade | Chave e relações | Fase |
|---|---|---|
| users | usuário único, hash de senha com salt, função | 1 |
| sessions | hash do token, FK de usuário, expiração | 1 |
| devices / device_identity | MAC usado para correlação na instalação, ID interno persistente, primeira observação, evidência mais recente, estado e edição manual | 2 |
| access_policies / router_operations | dispositivo, estado desejado, estado aplicado, revisão e último erro | 3 |
| profiles / groups / schedules | vínculos de dispositivo, intervalos locais e exceções por data | 4 |
| dns_categories / dns_rules / dns_events | escopo, correspondência, decisão e única contagem por consulta | 5 |
| list_sources / list_versions / domain_memberships | origem, hash, versões ativa e anterior, relação N:N para domínios | 6 |
| counter_samples / traffic_buckets | interface ou fila, geração do contador, timestamp e deltas | 7 |
| audit_events / backups | operador, instante, operação, objeto, resultado e metadados | 9 |

Usar timestamps UTC para eventos e America/Sao_Paulo inicialmente para horários de políticas. A classificação por domínio registra consultas DNS. Volume de tráfego vem das Simple Queues e interfaces WAN.

## V3.5

A Fase 3 registra solicitações em access_history com chave composta por dispositivo e ID da requisição. O vencimento é avaliado na leitura. O estado aplicado nesta etapa é not_applied.

Na descoberta, as fontes primárias admitem dispositivos pelo escopo monitorado. As tabelas de registro Wi-Fi enriquecem a observação usando MAC normalizado e VLAN quando disponível. Conflitos simultâneos ficam sem atribuição. Cada ciclo registra tempos por endpoint e resultado em SQLite; o banco retém os últimos 120 ciclos. Transações serializam o registro de solicitações simuladas e a auditoria correspondente. A bancada de escrita tem proprietário exclusivo por dispositivo, verificação de identidade e releitura após falhas.

## V3.9 R1

O build Vite gera um worker com lista explícita dos ativos públicos; sessões, inventário e alterações permanecem na API Go.
