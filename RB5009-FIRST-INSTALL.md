# Primeiro ensaio físico no RB5009

## Pré-verificação somente leitura

Executar [deploy/preflight.rsc](deploy/preflight.rsc) no terminal administrativo, sem aplicar mudanças. Registrar variante, versão, arquitetura, CPU/RAM antes do teste, pacote e modo Container, USB, filesystem, espaço, VETHs, bridges e REST HTTPS. Se suportado pela versão, consultar `/app/print` e `/app/settings/print`. Confirmar a rota de gerenciamento e a CA do certificado REST. Manter IPs e resultados reais fora do repositório.

## Alterações previstas para autorização

1. Transferir o TAR ARM64 da revisão escolhida para o volume USB após conferir o SHA-256. Verificar o suporte do importador ao arquivo com o RouterOS instalado. Preservar a imagem anterior.
2. Criar apenas os objetos exclusivos acordados: container `jekitik`, VETH dedicada, uma rede ou bridge se necessária, e um mount USB separado do diretório de extração. Selecionar IPs, gateway e VLAN somente após confirmar a topologia.
3. Montar o diretório persistente em `/data` com acesso do UID/GID 65532. Fornecer certificado e chave localmente. Manter HTTPS na porta 8443 e a administração restrita à rede administrativa. Fornecer credenciais RouterOS de leitura e o token de instalação por um canal privado.
4. Iniciar manualmente, validar acesso administrativo, bootstrap, autenticação, diagnóstico REST e descoberta nas interfaces autorizadas. Comparar com DHCP, ARP, IPv6, VLANs e Wi‑Fi quando disponível.
5. Confirmar persistência após reiniciar e recriar somente o container, preservando o mount. Só habilitar inicialização automática após a aceitação.
6. Para reverter, parar o container e desativar os objetos exclusivos criados no ensaio. Preservar o diretório de dados e o acesso administrativo. Qualquer regra de rede adicional deve constar separadamente no plano aprovado.

Os testes não incluem novos bloqueios, regras DNS, DHCP, Simple Queues, FastTrack ou reinício do RouterOS. Registrar as medições previstas em [RB5009-BENCHMARK.md](RB5009-BENCHMARK.md).

## V3.5

Na ficha do dispositivo, use o novo Dry Run apenas para conferir a interface e o histórico. O executor físico está fora do escopo deste ensaio. A pré-verificação requer acesso autorizado somente leitura.
