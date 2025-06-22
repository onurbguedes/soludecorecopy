# Execution Plans for TODO Items

Tackle one TODO at a time, ensuring each is fully implemented and tested before moving to the next.

Update models/domain as needed.
Update or create repositories.
Update or create usecases.
Update or create controllers and routes.
Add/modify middleware if required.
Write or update tests.
Update API documentation.

## 1. Rota de criar organização
**Goal:** Implement an endpoint to create an organization with a unique 8-character code.

**Plan:**
- Update the Organization model to include a unique 8-character code field.
- Implement a code generator utility for random, unique codes.
- In the organization creation usecase, generate and validate the code's uniqueness before saving.
- Add a POST endpoint in the route/controller for organization creation.
- Write tests for code uniqueness and endpoint behavior.
- Update API documentation.

**Relevant Areas:**
- `domain/organization.go`, `repository/organization_repository.go`, `usecase/organization_usecase.go`, `api/controller`, `api/route`

---

## 2. Rota de reset "codigo da organização"
**Goal:** Implement an endpoint to reset an organization's code and audit the change.

**Plan:**
- Add a PATCH/POST endpoint to reset the code for a given organization.
- Reuse the code generator and uniqueness validation.
- Implement an audit log (new table or log entry) to record code changes.
- Update the usecase and repository to handle code reset and logging.
- Write tests for code reset and audit.
- Update API documentation.

**Relevant Areas:**
- `usecase/organization_usecase.go`, `repository/organization_repository.go`, `api/controller`, `api/route`, (new) `repository/audit_log_repository.go`

---

## 3. Rota de cadastrar usuário com "codigo da organização"
**Goal:** Allow user registration with organization code validation.

**Plan:**
- Update user registration endpoint to accept organization code.
- Validate the code against the organizations table before creating the user.
- Ensure user is linked to the correct organization.
- Add necessary fields to the request/response models.
- Write tests for registration with valid/invalid codes.
- Update API documentation.

**Relevant Areas:**
- `api/controller/user_controller.go`, `usecase/user_usecase.go`, `repository/organization_repository.go`, `api/route`

---

## 4. Rota de atualizar dados do usuário
**Goal:** Implement user data update with permission checks.

**Plan:**
- Add/extend PUT/PATCH endpoint for user updates.
- Implement permission checks in middleware or usecase (e.g., only self or admin can update).
- Update usecase to enforce permissions.
- Write tests for permission scenarios.
- Update API documentation.

**Relevant Areas:**
- `api/controller/user_controller.go`, `usecase/user_usecase.go`, `api/middleware`, `api/route`

---

## 5. CRUD que vincula ou não aplicações a uma organização
**Goal:** Implement CRUD for linking/unlinking applications to organizations with validation.

**Plan:**
- Define/link application-organization relationship in the domain and repository.
- Add endpoints for create, read, update, delete links.
- Validate compatibility before linking (business rules).
- Update usecase logic for linking/unlinking.
- Write tests for all CRUD operations and validation.
- Update API documentation.

**Relevant Areas:**
- `domain/organization_subscription.go`, `repository/service_repository.go`, `usecase/service_usecase.go`, `api/controller/service_controller.go`, `api/route`

---

## 6. Rota de GET usuários de uma organização
**Goal:** List users of an organization with pagination.

**Plan:**
- Add GET endpoint to fetch users by organization ID.
- Implement pagination (limit, offset) in repository and controller.
- Update usecase to support pagination.
- Write tests for pagination and large datasets.
- Update API documentation.

**Relevant Areas:**
- `repository/organization_repository.go`, `usecase/organization_usecase.go`, `api/controller/organization_controller.go`, `api/route`

---

## 7. Rota de GET estatística de usuários de uma organização
**Goal:** Provide user statistics for an organization (name, last access, access count last month).

**Plan:**
- Add GET endpoint for user statistics by organization ID.
- Optimize queries for large organizations (indexes, efficient SQL).
- Aggregate data: last access, access count in the last month.
- Update usecase and repository to compute stats efficiently.
- Write tests for performance and correctness.
- Update API documentation.

**Relevant Areas:**
- `repository/user_log_repository.go`, `usecase/organization_usecase.go`, `api/controller/organization_controller.go`, `api/route`

---

## 8. Rota de deletar organização
**Goal:** Implement endpoint to delete an organization and handle related data.

**Plan:**
- Add DELETE endpoint for organizations.
- Ensure cascading or safe deletion of related data (users, links, logs, etc.).
- Update usecase and repository for safe deletion.
- Write tests for deletion and data integrity.
- Update API documentation.

**Relevant Areas:**
- `repository/organization_repository.go`, `usecase/organization_usecase.go`, `api/controller/organization_controller.go`, `api/route`

---

## 9. Rota de listar todas as categorias de aplicações das aplicações de uma organização

**Goal:** Implement an endpoint to list all unique application categories for a given organization.

**Plan:**
1.  **Domain Update:**
    *   Add a new method `GetServiceCategories(ctx context.Context, organizationID uint) ([]string, error)` to the `domain.OrganizationUsecase` interface. This method will encapsulate the logic for this feature.
    *   Confirm that the `Service` model's `Tags` field will be used to source the category names.

2.  **Usecase Implementation:**
    *   In `usecase/organization_usecase.go`, implement the new `GetServiceCategories` method.
    *   This method will use the existing `serviceRepository.GetByOrganization()` to fetch all services linked to the organization.
    *   It will then iterate through each service, parse the semicolon-delimited `Tags` string into a list of categories using the `internal.ParseDelimitedStrings` helper.
    *   Finally, it will aggregate all categories into a single list and filter it to return only the unique category names.

3.  **Controller Implementation:**
    *   In `api/controller/organization_controller.go`, create a new handler named `GetServiceCategoriesByOrganization`.
    *   This handler will parse the organization ID from the URL, call the new usecase method, and return the list of unique categories as a JSON response.

4.  **Route Registration:**
    *   In `api/route/route.go`, register a new `GET /organization/:id/service-categories` endpoint and map it to the new controller handler.

5.  **API Documentation:**
    *   Update the Swagger/Redoc documentation to reflect the new endpoint.

**Relevant Areas:**
-   `domain/organization.go`
-   `usecase/organization_usecase.go`
-   `api/controller/organization_controller.go`
-   `api/route/route.go`
-   `repository/service_repository.go` (will be consumed by the usecase)