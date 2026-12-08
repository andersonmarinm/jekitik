# MikroTik Apps

O manual oficial consultado documenta Apps no RouterOS 7.26. Ele descreve um YAML por app e um catálogo personalizado como array de definições de apps. A presença e o formato efetivos precisam ser confirmados na versão instalada no RB5009.

- `jekitik.yaml` será a definição importável do aplicativo. `apps.yaml` será o catálogo personalizado.
- Gerar ambos após verificar o registro público, digest multiarch, rede, persistência, portas, HTTPS e configuração DNS.
- Testar o YAML como app desabilitado antes de habilitar. Conferir VETH, bridge, encaminhamentos, regras geradas e o comportamento do proxy com o listener HTTPS do Jekitik.
- Validar instalação, atualização, persistência, rollback e remoção preservando backup. Manter a opção de instalação manual.
- A distribuição prevista é via catálogo personalizado, sem aprovação registrada no catálogo da MikroTik.

[Manual oficial do RouterOS Apps](https://manual.mikrotik.com/docs/containers/apps/)

## V3.5

A tag proposta do GHCR é 1.0.0-beta.1. Registre o digest e um pull anônimo bem-sucedido antes de incorporar a imagem no catálogo. O formato do YAML depende da versão do RouterOS instalada.

A imagem experimental V3.5 já tem pull anônimo verificado. O catálogo permanece pendente da validação da instalação, montagem e rede no RouterOS alvo e da definição dos serviços DNS.

Para preparar `jekitik.yaml` e `apps.yaml`, registrar o comportamento do UID/GID 65532 na montagem persistente `/data`, a montagem de TLS, o listener HTTPS 8443 e o acesso direto pela VETH. Validar a sobrevivência dos dados à recriação e o resultado da inicialização automática. Parametrizar bridge, disco, endereçamento e certificados no destino. Manter o catálogo pendente até verificar a instalação física e os requisitos de DNS.

O ensaio V3.6 utiliza a instalação manual. A homologação de `jekitik.yaml` e `apps.yaml` depende de confirmar as portas, os volumes persistentes, o certificado dedicado e o comportamento da rede na instalação física.

Na primeira partida física foram confirmados o TAR nativo de ARM64, o listener HTTPS 8443, a VETH dedicada em bridge existente e as montagens de dados e TLS em armazenamento EXT4. O catálogo deve contemplar arquivos de segredo em montagem somente leitura e TLS próprio. A importação dos YAMLs e a interação com o proxy do menu Apps requerem ensaio próprio.
