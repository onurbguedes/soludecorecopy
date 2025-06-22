                    # Arquitetura da API

                    ## Estrutura Geral
                    A API segue uma arquitetura RESTful, com endpoints organizados por recursos. Cada recurso possui rotas específicas para operações CRUD e outras funcionalidades.

                    ## Recursos e Rotas

                    ### Organização
                    - **POST /organizações**: Cria uma nova organização com um código único de 8 caracteres.
                    - **PUT /organizações/{id}/reset-codigo**: Reseta o código da organização para um novo valor único.
                    - **DELETE /organizações/{id}**: Deleta uma organização e seus dados relacionados.

                    ### Usuário
                    - **POST /usuarios**: Cadastra um novo usuário vinculado a uma organização.
                    - **PUT /usuarios/{id}**: Atualiza os dados de um usuário existente.
                    - **GET /organizações/{id}/usuarios**: Retorna a lista de usuários de uma organização com paginação.
                    - **GET /organizações/{id}/usuarios/estatisticas**: Retorna estatísticas de usuários de uma organização.

                    ### Aplicações
                    - **POST /organizações/{id}/aplicações**: Vincula uma aplicação a uma organização.
                    - **DELETE /organizações/{id}/aplicações/{appId}**: Remove a vinculação de uma aplicação com uma organização.

                    ## Melhorias Futuras
                    - Implementar autenticação e autorização robusta para todas as rotas.
                    - Adicionar suporte a filtros e ordenação nas rotas de listagem.
                    - Garantir que todas
