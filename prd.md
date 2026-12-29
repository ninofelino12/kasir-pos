# FELINO POS
## Product Requirements Document (PRD)

**Document Version:** 1.0.0  
**Project:** FELINO POS  
**Repository:** `ninofelino12/kasir-pos`  
**Status:** Draft for implementation  
**Primary Stack:** Go, PostgreSQL (Neon-compatible), HTML/Web UI, Vercel  
**Architecture:** Modular application using the FELINO ecosystem

---

## 1. Product Overview

FELINO POS is a modular Point of Sale application for retail operations. It combines cashier transactions, cashbox control, inventory management, and goods receiving.

The application extends the existing Go + PostgreSQL POS backend. Reusable capabilities such as database access, OCR, camera capture, parsing, AI-assisted matching, storage, logging, and API utilities should be integrated through FELINO modules when their repositories and interfaces are verified.

The product must remain usable as a conventional POS even when optional AI or OCR services are unavailable.

### 1.1 Product Goals

1. Process sales quickly and accurately.
2. Track cash entering and leaving each cashier cashbox.
3. Record opening balance, cash drops, expenses, closing counts, and cash differences.
4. Receive goods against delivery notes and purchase orders.
5. Use OCR to extract delivery-note information from camera images or uploaded files.
6. Let operators verify and correct OCR/parser results before posting inventory.
7. Maintain an auditable history of sales, cashbox activity, receiving, and stock movements.
8. Reuse FELINO modules rather than duplicating common infrastructure.

### 1.2 Non-Goals for Initial Release

- Full accounting/general ledger.
- Payroll and employee attendance.
- E-commerce storefront.
- Multi-company consolidation.
- Automatic approval of OCR results without human review.
- Complex procurement bidding and supplier payment automation.

---

## 2. Existing Application Baseline

The repository currently documents these capabilities:

- Go REST API with PostgreSQL.
- Product and category management.
- Barcode/SKU lookup.
- Customer management.
- Sales transactions and invoice lookup.
- Basic sales reports.
- Cashier web page.
- IndexedDB product cache and offline transaction queue.

The implementation must be audited before extending it. In particular, the current README notes that checkout does not decrement stock and that invoice-number lookup may read a different table from checkout. These are release-blocking consistency issues and must be resolved as part of the POS foundation.

This PRD defines the target behavior. It does not claim that every feature is already implemented.

---

## 3. Users and Roles

The initial role model is:

| Role | Main permissions |
|---|---|
| Administrator | Configure application, users, products, permissions, and all operational data |
| Supervisor | Approve voids, discounts above cashier limits, cashbox closing adjustments, and receiving |
| Cashier | Be selected at startup, open a cashbox session, create sales, accept payments, and submit closing count |
| Warehouse Operator | Capture delivery notes, prepare receiving records, and enter received quantities |
| Inventory Manager | Review stock movements, approve receiving, and manage stock corrections |

**Initial cashier access is selection-only, without a password or PIN.** At application startup, the user selects an active cashier profile from a list. This identifies who is operating the POS for transaction and cashbox attribution; it is not authentication and must not be treated as a security boundary. Password/PIN login and permission enforcement are deferred to a later phase. Sensitive actions must still record the selected cashier identity and timestamp.

---

## 4. Functional Requirements

### 4.1 Cashier Profiles and Startup Selection

The POS supports multiple cashier profiles. At the beginning of use, the operator must choose which cashier is currently using the application.

**Startup workflow**
1. Show a cashier selection screen before opening the POS workspace.
2. Display active cashier profiles with clear names and optional avatar/color identifiers.
3. Operator selects one cashier.
4. Store the selected cashier ID as the active POS identity for the current browser/device session.
5. Continue to the cashbox/session step and then the POS screen.
6. Provide a visible cashier name and a switch-cashier action.

**Initial release rules**
- No password, PIN, OTP, or account login is required.
- Cashier profiles are created and managed by an administrator or setup operator.
- Only active cashier profiles appear in the selection list.
- Every sale, cashbox session, cash movement, receiving action, and audit event must store the selected cashier/operator ID where applicable.
- Do not use a free-text cashier name as the identity key; use a stable cashier ID.
- Switching cashier must not silently transfer an active cashbox session. The current session must be closed or explicitly handed over through a recorded handover workflow.
- If the browser is refreshed, restore the selected cashier for that device session where possible. Provide an explicit switch-cashier option.
- Because there is no password, anyone with access to the device can select another cashier. Display this limitation in setup documentation.

**Future authentication**
- Password/PIN authentication can be added later without changing sale and cashbox ownership references.
- Keep cashier profile identity separate from authentication credentials.

### 4.2 Product and Category Management

- Create, view, update, and deactivate products and categories.
- Store product name, SKU, barcode, category, purchase price, selling price, unit, reorder level, and optional image.
- SKU and barcode must be unique when provided.
- Support barcode and SKU lookup during checkout.
- Support product search by name, SKU, or barcode.
- Prevent hard deletion of products referenced by posted transactions or stock movements.

### 4.3 POS / Sales

**Main workflow**

1. Cashier opens an active cashbox session.
2. Cashier scans barcode or searches for a product.
3. Product is added to the cart.
4. Cashier adjusts quantity or removes an item.
5. Application calculates subtotal, discount, tax, and total.
6. Cashier selects payment method and enters amount received.
7. Application validates payment and available stock.
8. Transaction is committed atomically.
9. Stock movements and cashbox movements are recorded.
10. Receipt/invoice is displayed and can be printed or saved.

**Requirements**

- Support cash and configurable non-cash payment methods.
- Support partial/multiple tender payments in a later phase; initial release may use one payment method per sale.
- Calculate change for cash payments.
- Use the selling price stored in the database, not a client-submitted price.
- Validate that quantities are positive and stock is sufficient, unless an authorized negative-stock policy is explicitly enabled.
- Generate unique invoice numbers safely under concurrent checkouts.
- Persist sale, sale items, payment, stock movements, and cashbox movement in one database transaction.
- Support transaction detail and reprint.
- Voids/refunds must be separate audited operations, not silent edits to posted sales.
- Offline sales must have a stable client-generated idempotency key to prevent duplicate posting during synchronization.

### 4.4 Cashbox Management

Each cashier shift operates with a cashbox session.

**Cashbox workflow**

1. Cashier selects an assigned cashbox.
2. Cashier enters opening cash balance.
3. System opens a cashbox session.
4. Cash sales and cash refunds/expenses are associated with the active session.
5. Cashier may record authorized cash-in or cash-out movements.
6. At shift end, cashier enters the physical cash count by denomination or total.
7. System calculates expected balance and difference.
8. Supervisor reviews and closes the session when required.

**Cashbox movement types**

- Opening balance.
- Cash sale.
- Cash refund.
- Cash in / cash addition.
- Cash out / cash drop.
- Operational expense.
- Closing adjustment, requiring supervisor authorization.

**Calculation**

`expected_closing = opening_balance + cash_in + cash_sales - cash_refunds - cash_out - cash_expenses`

`cash_difference = counted_closing - expected_closing`

Non-cash payments must not increase physical cashbox balance. Each movement must store amount, type, reference, timestamp, actor, note, and approval metadata where applicable.

**Requirements**

- A cashbox cannot have more than one active session if configured as single-session.
- A cashier cannot close another cashier's session without permission.
- Closed sessions are immutable; corrections use adjustment records.
- Show expected cash, counted cash, and difference.
- Record who opened, counted, reviewed, and closed the session.
- Provide cashbox session history and movement detail.
- Cashbox reports must reconcile with payment records.

### 4.5 Goods Receiving

Goods receiving records inventory arriving from a supplier.

**Receiving workflow**

1. Warehouse operator creates a receiving draft.
2. Operator selects supplier and optionally a purchase order.
3. Operator captures or uploads the delivery-note image.
4. OCR extracts document text.
5. Parser converts the text into structured header and item data.
6. AI-assisted matching suggests links between document item descriptions and existing products.
7. Operator reviews and corrects supplier, document number, date, product mapping, quantity, and unit.
8. System validates duplicates, quantities, and purchase-order differences.
9. Authorized user approves the receiving.
10. System posts stock movements and updates inventory.
11. Original image, OCR text, parsed data, corrections, and approval history remain linked to the receiving record.

**Receiving requirements**

- Support receiving with or without a purchase order.
- Capture supplier, delivery-note number, delivery date, received date, and reference.
- Support multiple line items.
- Store document quantity and actual received quantity separately when necessary.
- Support partial delivery and over/under delivery flags.
- Support damaged or rejected quantity with a reason.
- Do not update inventory while the record is a draft or pending review.
- Inventory is updated only once, when an authorized user posts the receiving.
- Prevent duplicate posting through idempotency and status checks.
- Allow manual entry if OCR is unavailable or inaccurate.

### 4.6 OCR and Document Intelligence

OCR is an assistance tool, not the source of truth.

**Pipeline**

`Camera / Upload -> Original File Storage -> OCR -> Raw Text -> Parser -> Structured Data -> Product Matching -> Human Review -> Approval -> Inventory Posting`

**OCR output should preserve**

- Original text.
- Text blocks and line ordering when available.
- Confidence scores when provided by the OCR engine.
- Page/image reference.
- Processing status and error details.

**Parser output should include**

- Document type.
- Supplier identity candidate.
- Document number and date.
- Item description.
- Quantity and unit.
- Optional SKU/barcode and price if present.
- Source text or bounding-box reference for traceability.

**AI-assisted matching**

- Suggest a product match using description, SKU, barcode, and known supplier aliases.
- Return structured output with match confidence and explanation.
- Never silently replace operator-selected product mapping.
- Never approve a receiving or post inventory.
- Allow the operator to mark a suggestion as correct or incorrect.

**Review UI**

- Show the original document beside extracted fields.
- Highlight low-confidence or unmatched fields.
- Allow line-level product mapping and quantity correction.
- Show validation errors before approval.
- Keep a record of original extracted values and user corrections.

### 4.7 Inventory and Stock Ledger

- Maintain current stock per product and location.
- Record every stock change as an immutable stock movement.
- Movement sources include sale, receiving, refund, stock adjustment, and transfer.
- Store reference type, reference ID, quantity in/out, resulting balance, actor, and timestamp.
- Posted sales decrease stock.
- Posted goods receiving increases stock.
- Voids/refunds and corrections create compensating movements.
- Stock balance must be reconcilable from the movement ledger.
- Use database transactions and row-level locking or equivalent concurrency control for stock-sensitive operations.

### 4.8 Customers

- Create and update customer records.
- Store name, phone, email, and optional membership information.
- Allow checkout without selecting a customer.
- Link customer to a sale when provided.
- Avoid exposing unnecessary customer data in public endpoints.

### 4.9 Reports

Initial reports:

- Sales by date range.
- Sales by cashier.
- Sales by payment method.
- Product sales summary.
- Cashbox session reconciliation.
- Cash-in/cash-out history.
- Goods receiving by supplier and date.
- Stock movement history.
- OCR processing and review status.

Reports must use consistent date/time handling and must distinguish draft, posted, voided, and refunded records.

---

## 5. Application Screens

### 5.1 Main Navigation

- Cashier Selection (startup screen)
- Dashboard
- POS / Cashier
- Products
- Categories
- Customers
- Cashboxes
- Cashbox Sessions
- Goods Receiving
- Delivery Documents
- Inventory / Stock Ledger
- Reports
- Settings

### 5.2 POS Screen

- Product search and barcode input.
- Cart with quantity controls.
- Customer selector.
- Discount and tax controls subject to permission.
- Payment panel.
- Total, amount received, and change.
- Checkout confirmation.
- Receipt view and reprint.

### 5.3 Cashbox Screen

- Assigned cashbox and active session status.
- Opening balance.
- Movement timeline.
- Cash-in/cash-out form.
- Expected cash balance.
- Closing count.
- Difference and supervisor review status.

### 5.4 Goods Receiving Screen

- Receiving list with status filters.
- New receiving form.
- Camera capture and file upload.
- Original document preview.
- OCR processing status.
- Extracted header and item lines.
- Product matching controls.
- Discrepancy indicators.
- Review and approval actions.

---

## 6. Data Model

The following is a logical target model. Names and columns must be reconciled with the existing `schema_pos.sql` before migrations are written.

| Table | Purpose |
|---|---|
| `pos_categories` | Product categories |
| `pos_products` | Product master |
| `pos_customers` | Customer master |
| `pos_cashiers` | Cashier profiles selected at POS startup; no credentials in initial release |
| `pos_users` | Administrative/authenticated users, if auth is implemented locally |
| `pos_sales` | Sales header |
| `pos_sale_items` | Sales detail |
| `pos_payments` | Payment records |
| `pos_cashboxes` | Cashbox master |
| `pos_cashbox_sessions` | Opening and closing session |
| `pos_cashbox_movements` | Cashbox ledger |
| `pos_suppliers` | Supplier master |
| `pos_purchase_orders` | Optional purchase order header |
| `pos_purchase_order_items` | Purchase order detail |
| `pos_goods_receipts` | Goods receiving header |
| `pos_goods_receipt_items` | Goods receiving detail |
| `pos_delivery_documents` | Original delivery-note metadata |
| `pos_ocr_results` | OCR output and processing status |
| `pos_stock_movements` | Inventory ledger |
| `pos_audit_logs` | Important user actions and corrections |
| `pos_idempotency_keys` | Duplicate request protection |

### 6.1 Data Integrity Rules

- Use primary keys and foreign keys for business relationships.
- Use unique constraints for invoice number and supplier/document number where appropriate.
- Use numeric types suitable for Rupiah amounts; do not use floating-point for money.
- Store timestamps consistently in UTC and render in the configured local timezone.
- Use explicit status fields and valid state transitions.
- Posted business records must not be physically deleted.
- Financial and stock changes must be transactional.
- Add indexes for common search and reporting filters.

---

## 7. API Requirements

Keep the existing REST API style and introduce versioning when a breaking contract is required.

### 7.1 Existing API Areas to Preserve

- `GET /health`
- `GET|POST /categories`
- `GET|POST /products`
- `GET /products/barcode`
- `GET /products/sku`
- `GET|POST /customers`
- `GET|POST /transactions`
- `GET /transactions/invoice`
- `POST /reports`

### 7.2 Proposed New Endpoints

| Method | Path | Purpose |
|---|---|---|
| GET | `/cashboxes` | List cashboxes |
| POST | `/cashboxes` | Create cashbox |
| GET | `/cashboxes/{id}/sessions` | List sessions |
| POST | `/cashboxes/{id}/sessions/open` | Open session |
| POST | `/cashbox-sessions/{id}/movements` | Record cash movement |
| POST | `/cashbox-sessions/{id}/close` | Submit closing count |
| POST | `/cashbox-sessions/{id}/approve-close` | Approve closing |
| GET | `/suppliers` | List suppliers |
| POST | `/goods-receipts` | Create receiving draft |
| GET | `/goods-receipts/{id}` | Get receiving detail |
| POST | `/goods-receipts/{id}/documents` | Upload delivery-note image |
| POST | `/documents/{id}/ocr` | Start OCR |
| GET | `/documents/{id}/ocr-result` | Get OCR result |
| POST | `/goods-receipts/{id}/parse` | Parse extracted text |
| PUT | `/goods-receipts/{id}` | Update draft/review data |
| POST | `/goods-receipts/{id}/approve` | Approve and post receiving |
| GET | `/inventory/movements` | List stock movements |
| GET | `/reports/cashbox` | Cashbox reconciliation |
| GET | `/reports/receiving` | Goods receiving report |

All write endpoints must validate input, return consistent JSON errors, and enforce idempotency where duplicate submissions could create duplicate financial or stock records.

---

## 8. FELINO Module Integration

The application should consume the module registry in `module-registry.yaml` and module contracts in `modules.md`.

| Capability | FELINO module |
|---|---|
| Application lifecycle and module coordination | FELINO-CORE |
| PostgreSQL access and migrations | FELINO-DB |
| AI provider and model selection | FELINO-AI |
| Text extraction from document images | FELINO-OCR |
| Browser camera and image capture | FELINO-CAMERA |
| OCR text to structured delivery-note data | FELINO-PARSER |
| Original document storage | FELINO-STORAGE |
| Authentication and authorization | FELINO-AUTH |
| Structured logging and audit support | FELINO-LOG |
| HTTP routing and API utilities | FELINO-API |

**Integration rules**

1. Verify each repository, release, API, and Go module path before adding it as a dependency.
2. Do not assume proposed interfaces in `modules.md` already exist in code.
3. Wrap modules behind application adapters so implementations can be replaced.
4. The POS business layer owns sale, cashbox, receiving, and stock rules.
5. OCR and AI modules provide suggestions and extracted data only.
6. If an optional module is unavailable, manual workflows must remain usable.
7. Keep secrets in environment variables, never in Git.

---

## 9. Offline and Synchronization

The existing application documents IndexedDB caching and an offline transaction queue.

Target behavior:

- Cache product catalog for cashier use.
- Assign each offline sale a globally unique client transaction ID.
- Queue sales locally while offline.
- Sync when connectivity returns.
- Use server-side idempotency to prevent duplicate sales.
- Revalidate prices and stock on the server before final posting.
- Clearly show pending, synced, and failed transactions.
- Do not allow offline goods receiving to update central stock until synchronized and approved.
- Cashbox session state must be reconciled before accepting conflicting online/offline actions.

---

## 10. Security, Audit, and Reliability

- Validate all input on the server.
- Use parameterized SQL.
- Restrict sensitive operations by role and permission.
- Do not expose database credentials or provider API keys to the browser.
- Protect uploaded documents with access control and size/type validation.
- Log approval, void, refund, stock adjustment, cashbox close, and document correction events.
- Avoid storing full payment card details.
- Use database transactions for checkout, receiving posting, and cashbox operations.
- Provide health checks for database and configured modules.
- Return actionable errors without leaking secrets or internal stack traces.

---

## 11. Non-Functional Requirements

| Area | Requirement |
|---|---|
| Platform | Mobile-friendly web application and desktop browser |
| Backend | Go REST API |
| Database | PostgreSQL, compatible with Neon |
| Deployment | Vercel-compatible deployment and local development |
| Currency | Indonesian Rupiah (IDR), integer minor-unit strategy documented consistently |
| Performance | Common cashier interactions should feel immediate; avoid unnecessary network round trips |
| Reliability | No duplicate posting of sales, cash movements, or receiving |
| Maintainability | Modular packages and documented API contracts |
| Observability | Structured logs, health checks, and error tracing |
| Accessibility | Readable contrast, keyboard-friendly cashier workflow, clear status indicators |

---

## 12. Acceptance Criteria

### Cashier Selection
- Application displays active cashier profiles before entering the POS.
- Operator can select a cashier without entering a password or PIN.
- The selected cashier ID is attached to sales and cashbox sessions.
- Switching cashier cannot silently take over an active session.
- Inactive cashier profiles cannot be selected.

### POS
- A cashier can scan/search products, build a cart, and complete a sale.
- Checkout uses authoritative database prices.
- Sale, payment, stock movement, and cashbox movement remain consistent after success or failure.
- Insufficient stock prevents checkout unless an explicit authorized policy permits it.
- Invoice numbers remain unique under concurrent requests.

### Cashbox
- Cashier can open a session with an opening balance.
- Cash sales increase expected cash; non-cash sales do not.
- Cash-in, cash-out, refunds, and expenses are recorded with references.
- Closing count calculates the expected balance and difference correctly.
- Closed sessions cannot be silently edited.

### Goods Receiving and OCR
- Operator can create a receiving draft and attach a delivery-note image.
- OCR output is retained with the original document.
- Parser returns structured header and item lines when information is readable.
- Operator can correct extracted values and product matches.
- OCR failure does not block manual receiving.
- Inventory changes only after authorized posting.
- Repeated approval requests do not post stock twice.

### Inventory and Audit
- Every stock change has a traceable movement record.
- Stock ledger can be reconciled with current stock.
- Important corrections and approvals record actor and timestamp.

### Modules
- Application starts when all required modules are configured.
- Optional OCR/AI modules can be disabled without disabling ordinary POS sales.
- Incompatible or missing required modules produce clear startup errors.

---

## 13. Delivery Roadmap

### Phase 0: Audit and Stabilize Existing POS
- Inspect current Go handlers, models, and `schema_pos.sql`.
- Fix invoice-number source and concurrency.
- Make checkout atomic.
- Add stock decrement and stock movement ledger.
- Add idempotency protection.
- Add tests for sale calculations and rollback behavior.

### Phase 1: Cashbox Foundation
- Cashbox master.
- Open/close sessions.
- Cash movement ledger.
- Link cash sales and refunds to sessions.
- Cashbox reconciliation report.

### Phase 2: Goods Receiving Without OCR
- Supplier master.
- Receiving draft and item lines.
- Manual review and approval.
- Stock posting and movement ledger.
- Purchase order matching as an optional workflow.

### Phase 3: OCR Document Workflow
- Camera and upload.
- Document storage.
- OCR integration.
- Parser integration.
- Side-by-side review interface.
- Manual correction and approval.

### Phase 4: AI Assistance and Reporting
- Configurable OpenRouter model selection.
- Supplier-specific product aliases.
- AI-assisted product matching.
- Confidence and exception review.
- Operational reports and dashboard.

### Phase 5: Hardening
- Optional PIN/password authentication and permission enforcement.
- Authentication and permissions.
- Offline synchronization reliability.
- Audit log review.
- Load, security, and recovery testing.
- Production deployment checklist.

---

## 14. Open Technical Decisions

These decisions must be confirmed during implementation, not guessed in business logic:

1. Whether a cashbox is assigned to one cashier or shared by a shift. Initial default: one active cashier identity per cashbox session.
2. Whether multiple payment methods per sale are required in the first release.
3. Whether negative stock is always blocked or allowed by supervisor permission.
4. Whether receiving requires a purchase order or supports direct delivery.
5. Which OCR engine and storage provider are selected from verified FELINO module implementations.
6. Which authentication module and user identity source will be used.
7. Whether multiple store locations are required in the first release.

---

## 15. Definition of Done

A feature is complete when:

- Business rules are implemented server-side.
- Database migrations and rollback strategy are documented.
- API contracts are documented.
- Validation and permission checks are implemented.
- Unit and integration tests pass.
- Failure and retry behavior is tested.
- Audit records are produced for sensitive actions.
- UI supports the complete workflow on mobile and desktop.
- Documentation and module registry are updated.

---

**End of PRD**
