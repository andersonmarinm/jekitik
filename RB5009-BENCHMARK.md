# Benchmark RB5009

## V3.9 R1 no RB5009 com inventário persistido

| Medida | Resultado observado |
|---|---:|
| Inicialização até HTTPS após o comando de partida | 2,87 s |
| RAM do container, sete amostras a cada cinco segundos | 12,6–13,2 MiB |
| CPU do container na mesma janela | 0–1,3% |
| CPU do roteador | 4–19% |
| RAM livre do roteador | 290,3–299,3 MiB |
| Tamanho do container informado pelo RouterOS | 12,9 MiB |
| Tempo de três sincronizações consecutivas após a troca | 3,248 / 4,403 / 4,552 s |
| Diagnóstico HTTPS via portal, cinco solicitações | 9–20 ms |
| Transferência de HTML, JS, CSS, manifesto e worker | 47 ms |
| Evento load no Chrome, uma navegação por ponte de loopback com TLS até a origem | 84 ms |

Imediatamente antes da troca, a leitura da V3.7 R1 indicou 19,7 MiB de RAM, CPU de 0,5% e 12,7 MiB em disco. A amostra histórica registrou 3,51 s de partida e 4,58 s de sincronização. As janelas e cargas diferem. O tempo do diagnóstico inclui o portal e a chamada de leitura ao RouterOS. O evento load mede a navegação inicial e o carregamento assíncrono do inventário pode terminar depois.

Status: pré-verificação física realizada. O primeiro ensaio físico com a Beta1 foi executado. Registre variante, build RouterOS, tamanho da imagem, SSD, topologia, versões de listas, intervalo de coleta e baseline sem o container.

| Dimensão | Cenários |
|---|---|
| Dispositivos | 10, 25, 50, 100 e 200 |
| Domínios | 50 mil, 100 mil, 250 mil, 500 mil e 1 milhão |
| Tráfego | 100, 300, 500 e 1.000 Mbps |
| Topologia | IPv4/IPv6, VLANs e múltiplas WANs |
| Resiliência | Reinício, queda de DNS, armazenamento e atualização de listas |

Medir CPU, memória ociosa e de pico, latência DNS, QPS, throughput, espaço, tempo de importação, efeito das Simple Queues e FastTrack. Interromper progressão se a estabilidade do roteador estiver em risco. Metas iniciais: até 128 MB em operação normal e imagem preferencialmente até 100 MB.

## Registro do primeiro ensaio

Preencher variante, build RouterOS e digest da imagem. Registrar CPU/RAM com a mesma topologia antes e depois, por cinco minutos em repouso. Medir tempo da partida até o primeiro HTTPS bem-sucedido, duração de três sincronizações e latência da API nas mesmas condições. Registrar o consumo do container e do disco, quantidade por fonte, sobreposição de MACs, descobertas ausentes e erros após reinício e recriação. Manter os resultados de VM em HOMOLOGATION.md; as amostras de pré-verificação ficam no relatório privado.

## V3.5

A pré-verificação registrou CPU, memória livre, espaço no USB e latência REST em uma amostra pontual. As medições durante e após a instalação, o tempo de sincronização e o consumo próprio do container dependem de sua execução física.

## V3.6

Antes do primeiro boot, foram coletadas onze amostras ao longo de cinco minutos. O registro privado inclui latência REST, CPU, RAM e espaço disponível. A primeira partida física respondeu por HTTPS, ainda com a integração de inventário desabilitada. Esse consumo de repouso deve ser comparado separadamente à carga durante a descoberta.

A janela final da R2 cobriu cinco minutos e seis conclusões distintas de sincronização após a recriação. O portal registrou estado conectado nas onze amostras. A instrumentação atual fornece o instante de conclusão de cada coleta; medir a duração individual exige registrar também o instante de início. O detalhamento de recursos, contagens e estados dos demais serviços fica no relatório privado.

Na V3.7, consultar o diagnóstico de sincronização para início, fim, duração e latência de cada fonte. Comparar separadamente coletas iniciadas pelo Mac e coletas executadas dentro do container. Repetir o benchmark físico da R2 após atualização autorizada, mantendo a carga, topologia e duração das janelas.

A primeira amostragem física da R1 registrou sete leituras ao longo de 30 segundos. O container utilizou entre 9,2 e 12,1 MiB de RAM, com CPU de 0 a 0,6%. A janela curta descreve a carga observada durante o aceite e não sustenta uma comparação de desempenho com janelas diferentes da R2. O custo de encaminhamento com políticas ativas continua reservado à bancada de rede.

Na V3.8, as falhas de partida registradas na janela da R1 ocorreram em múltiplas fontes simultaneamente; uma coleta subsequente voltou a completar todas as consultas. A instrumentação anterior não guardava a causa de transporte. A nova discriminação deve ser conferida numa próxima atualização autorizada. O teste de 130 ciclos acelerados usa HTTPS e SQLite de bancada; seu tempo não representa o encaminhamento pelo roteador.

## V3.9 R1

Separar bytes do bundle e armazenamento do cache no cliente de consumo no RB5009. Repetir as amostras de CPU e RAM após aprovação do digest.

No smoke test ARM64 nativo do CI, a amostra V3.9 R1 registrou 3,875 MiB de RAM e 0,00% de CPU; a V3.8 registrou 3,848 MiB e 0,00%. No AMD64 os valores foram 3,988 MiB e 0,00%, contra 3,996 MiB e 0,00%. As leituras pontuais são de bancada com inventário de teste. A imagem local ARM64 passou de 13.398.982 para 13.530.054 bytes. Os ativos públicos do build destinados ao cache do navegador somam 2.108.615 bytes antes de compressão e sobrecarga do navegador.
