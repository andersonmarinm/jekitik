# Benchmark RB5009

Status: aguardando bancada física. Registre variante, build RouterOS, tamanho da imagem, SSD, topologia, versões de listas, intervalo de coleta e baseline sem o container.

| Dimensão | Cenários |
|---|---|
| Dispositivos | 10, 25, 50, 100 e 200 |
| Domínios | 50 mil, 100 mil, 250 mil, 500 mil e 1 milhão |
| Tráfego | 100, 300, 500 e 1.000 Mbps |
| Topologia | IPv4/IPv6, VLANs e múltiplas WANs |
| Resiliência | Reinício, queda de DNS, armazenamento e atualização de listas |

Medir CPU, memória ociosa e de pico, latência DNS, QPS, throughput, espaço, tempo de importação, efeito das Simple Queues e FastTrack. Interromper progressão se a estabilidade do roteador estiver em risco. Metas iniciais: até 128 MB em operação normal e imagem preferencialmente até 100 MB.

## Registro do primeiro ensaio

Preencher variante, build RouterOS e digest da imagem. Registrar CPU/RAM com a mesma topologia antes e depois, por cinco minutos em repouso. Medir tempo da partida até o primeiro HTTPS bem-sucedido, duração de três sincronizações e latência da API nas mesmas condições. Registrar o consumo do container e do disco, quantidade por fonte, sobreposição de MACs, descobertas ausentes e erros após reinício e recriação. Manter os resultados de VM em HOMOLOGATION.md; as métricas físicas ainda não foram coletadas.

## V3.5

A V3.5 permanece pendente de acesso somente leitura e autorização de instalação. Nenhuma métrica física foi coletada.
