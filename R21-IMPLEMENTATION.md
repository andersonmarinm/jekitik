# V1.0 Beta2.1 — R21
Base R20 0c756074479539c8f9a20f69a133e7bb6f154942. Publicação Beta exclusiva; Stable R19 preservada.
- Lista de aplicativos usa o mesmo componente visual de linhas e switches do Filtro de conteúdo. Logos locais, nome e cobertura inicial; verde quando bloqueio específico configurado, cinza quando ausente. Filtragem inativa continua explicitamente sinalizada.
- Interruptor ligado configura regra app block; desligado remove a regra específica (delete), não cria allow. Permissões explícitas existentes permanecem até edição; ligação substitui uma permissão específica por bloqueio. Outras políticas continuam aplicáveis. Confirmação de alteração em filtragem ativa preservada.
- Domínios associados, categoria, contagens, política e ranking permanecem acessíveis em detalhes recolhidos; regras avançadas permitem allow/block/delete. Nenhuma modificação do motor DNS, catálogo, SQLite, inventário ou políticas existentes na instalação.
- Testes locais e CI obrigatórios; teste visual mede alinhamento e tamanho de alvos em 320,390,768,1280 px, ambos os temas, persistência de regra e remoção. Aceite físico pendente. Nenhuma intervenção no Munich.
