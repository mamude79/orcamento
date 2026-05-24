# Feature Specification: Personal Finance API MVP

**Feature Branch**: `001-personal-finance-api`

**Created**: 2026-05-24

**Status**: Draft

**Input**: User description: "A ideia para esse MVP sera um backend para Financas Pessoais. Devera ter lancamentos com cartao de credito, compras em PIX, pagamento de boletos. Devera ter filtros por periodo. Sem necessidade de usuario admin."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Registrar lancamentos financeiros (Priority: P1)

Como pessoa que controla as proprias financas, quero registrar despesas de
cartao de credito, compras em PIX e pagamentos de boletos para manter um
historico centralizado dos meus gastos.

**Why this priority**: Sem o registro dos lancamentos, o MVP nao entrega valor
principal de controle financeiro.

**Independent Test**: Criar um lancamento valido para cada metodo de pagamento
suportado e confirmar que cada registro fica disponivel para consulta com seus
dados essenciais.

**Acceptance Scenarios**:

1. **Given** dados validos de uma compra no cartao de credito, **When** o lancamento e registrado, **Then** o sistema armazena valor, data, descricao e metodo de pagamento como cartao de credito.
2. **Given** dados validos de uma compra em PIX, **When** o lancamento e registrado, **Then** o sistema armazena valor, data, descricao e metodo de pagamento como PIX.
3. **Given** dados validos de um boleto pago, **When** o lancamento e registrado, **Then** o sistema armazena valor, data, descricao e metodo de pagamento como boleto.

---

### User Story 2 - Consultar lancamentos por periodo (Priority: P2)

Como pessoa que acompanha gastos mensais, quero consultar lancamentos por
periodo para visualizar apenas as despesas de um intervalo especifico.

**Why this priority**: O filtro por periodo e necessario para transformar os
lancamentos em informacao util para acompanhamento financeiro.

**Independent Test**: Registrar lancamentos em datas diferentes, consultar um
intervalo definido e confirmar que somente os lancamentos dentro do periodo sao
retornados.

**Acceptance Scenarios**:

1. **Given** lancamentos antes, dentro e depois de um periodo, **When** consulto pelo periodo, **Then** somente os lancamentos com data dentro do intervalo sao retornados.
2. **Given** um periodo sem lancamentos, **When** consulto pelo periodo, **Then** o sistema retorna uma lista vazia sem erro.

---

### User Story 3 - Ver detalhes de um lancamento (Priority: P3)

Como pessoa que revisa despesas, quero acessar os detalhes de um lancamento
especifico para conferir valor, data, descricao e metodo de pagamento.

**Why this priority**: A consulta detalhada facilita auditoria manual e correcao
futura sem exigir uma area administrativa.

**Independent Test**: Registrar um lancamento, buscar seu detalhe pelo
identificador e confirmar que os dados retornados correspondem ao registro
criado.

**Acceptance Scenarios**:

1. **Given** um lancamento existente, **When** consulto seus detalhes, **Then** o sistema retorna valor, data, descricao, metodo de pagamento e identificador.
2. **Given** um identificador inexistente, **When** consulto seus detalhes, **Then** o sistema informa que o lancamento nao foi encontrado.

---

### Edge Cases

- Lancamento com valor zero ou negativo deve ser rejeitado.
- Lancamento sem data, descricao ou metodo de pagamento deve ser rejeitado.
- Metodo de pagamento diferente de cartao de credito, PIX ou boleto deve ser rejeitado.
- Periodo com data inicial posterior a data final deve ser rejeitado.
- Periodo com apenas uma das datas informadas deve ser rejeitado para evitar resultado ambiguo.
- Datas no limite do periodo devem ser incluidas no resultado.
- Consulta de lista sem lancamentos deve retornar lista vazia.
- Identificador inexistente deve retornar resposta clara de nao encontrado.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST allow creation of financial entries for credit card purchases, PIX purchases, and boleto payments.
- **FR-002**: System MUST store each financial entry with identifier, amount, occurrence date, description, payment method, creation timestamp, and last update timestamp.
- **FR-003**: System MUST validate that amount is greater than zero.
- **FR-004**: System MUST validate that occurrence date, description, amount, and payment method are present.
- **FR-005**: System MUST restrict payment method to credit card, PIX, or boleto.
- **FR-006**: System MUST allow listing financial entries filtered by an inclusive start date and inclusive end date.
- **FR-007**: System MUST reject period filters where the start date is after the end date.
- **FR-008**: System MUST reject period filtering when only one boundary date is provided.
- **FR-009**: System MUST allow retrieval of one financial entry by identifier.
- **FR-010**: System MUST return an empty list when a valid period has no matching entries.
- **FR-011**: System MUST return a clear not-found result when a requested financial entry does not exist.
- **FR-012**: System MUST not include admin-user management or admin-only workflows in this MVP.
- **FR-013**: API MUST define REST endpoints with method, path, request schema, response schema, status codes, and error format.
- **FR-014**: System MUST validate monetary values, dates, identifiers, and payment method fields at system boundaries.
- **FR-015**: System MUST emit structured operational records for validation failures and financial-record mutations without exposing sensitive data.

### Key Entities *(include if feature involves data)*

- **Financial Entry**: A personal finance record representing one expense. Key attributes: identifier, amount, occurrence date, description, payment method, creation timestamp, and last update timestamp.
- **Payment Method**: The allowed classification for how an expense was paid. Values: credit card, PIX, boleto.
- **Period Filter**: A date interval used to list entries. Key attributes: inclusive start date and inclusive end date.

### API Contract Requirements *(mandatory for backend features)*

- **Endpoint(s)**:
  - `POST /entries` creates a financial entry.
  - `GET /entries?startDate={date}&endDate={date}` lists entries in an inclusive period.
  - `GET /entries/{id}` retrieves one financial entry by identifier.
- **Request Schema(s)**:
  - Create entry: `amount` greater than zero, `date` required, `description` required, `paymentMethod` one of `credit_card`, `pix`, or `boleto`.
  - List entries: `startDate` and `endDate` must both be present and must form a valid period.
  - Get entry: `id` must be present in the path.
- **Response Schema(s)**:
  - Entry response includes `id`, `amount`, `date`, `description`, `paymentMethod`, `createdAt`, and `updatedAt`.
  - List response includes an array of entry responses.
  - Error response includes a stable error code and human-readable message.
- **Status Codes**:
  - Successful create returns created result.
  - Successful list and detail queries return successful result.
  - Validation failures return invalid-request result.
  - Missing entry returns not-found result.
  - Unexpected failures return generic failure result without internal details.
- **Period Filtering**: `startDate` and `endDate` are inclusive; entries dated on either boundary are included.
- **Logging Events**: Entry creation, validation failure, not-found lookup, and unexpected failure must be recorded without full sensitive payloads.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A user can register a valid credit card, PIX, or boleto expense with all required information in one request.
- **SC-002**: 100% of invalid entries missing required fields or using unsupported payment methods are rejected with a clear reason.
- **SC-003**: A user can retrieve only the entries inside a requested period, including entries on the start and end dates.
- **SC-004**: A valid period with no entries returns an empty result without being treated as an error.
- **SC-005**: The MVP scope contains no admin-user creation, admin-user listing, or admin-only permission workflow.

## Assumptions

- The MVP serves a single personal finance context and does not require admin users.
- Authentication and multi-user ownership are outside this first feature unless added by a later specification.
- All financial entries in this MVP are expenses, not income or transfers.
- Period filtering uses the financial entry occurrence date, not the creation timestamp.
- Monetary values use a precision-safe representation and keep the currency implicit for the MVP.
