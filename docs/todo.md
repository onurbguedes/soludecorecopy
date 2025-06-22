1. Rota de criar organização
Toda organização deve ter um atributo chamado "codigo da organização" 8 caracteres aleatórios únicos no banco.
* Sugestão: Validar a unicidade do código antes de salvar no banco para evitar conflitos.

2. Rota de reset "codigo da organização"
Troca o código da organização por outro e salva.
* Sugestão: Implementar um mecanismo de auditoria para registrar alterações no código da organização.

3. Rota de cadastrar usuário com "codigo da organização"
* nome 
* email
* função 
* código da organização
* senha
* Sugestão: Validar o código da organização antes de cadastrar o usuário para garantir que ele pertence a uma organização válida.

4. Rota de atualizar dados do usuário
* Sugestão: Implementar controle de permissões para garantir que apenas usuários autorizados possam atualizar dados.

5. CRUD que vincula ou não aplicações a uma organização
* Sugestão: Adicionar validação para garantir que as aplicações vinculadas sejam compatíveis com a organização.

6. Rota de GET usuários de uma organização
* Sugestão: Implementar paginação para evitar sobrecarga em organizações com muitos usuários.

7. Rota de GET estatística de usuários de uma organização
* nome
* último acesso
* quantidade de acessos no último mês
* Sugestão: Otimizar consultas ao banco para evitar lentidão em organizações com muitos usuários.

8. Rota de deletar organização
* Sugestão: Adicionar uma rota para deletar organizações, garantindo que todos os dados relacionados sejam tratados corretamente.