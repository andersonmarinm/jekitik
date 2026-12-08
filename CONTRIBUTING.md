# Contribuindo com o Jekitik

Abra uma issue descrevendo o comportamento esperado, a versão do Jekitik e, quando pertinente, o modelo do roteador e a versão RouterOS. Use dados sintéticos e remova credenciais, IPs internos, endereços MAC reais, nomes e históricos de navegação de exemplos e capturas.

Para mudanças de código, compile o frontend, execute `go vet ./...` e `go test -race ./...` e atualize a documentação pertinente. Prefira testes sobre fixtures e mantenha a leitura RouterOS separada de futuras alterações de configuração.

O código original e as contribuições ao Jekitik são distribuídos sob [GPL-3.0-only](LICENSE). Para vulnerabilidades, siga [SECURITY.md](SECURITY.md).
