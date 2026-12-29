# FELINO POS
## Module Registry & Integration Specification

**Version:** 1.0.0  
**Project:** FELINO POS  
**Architecture:** Modular Application  
**Ecosystem:** FELINO

---

## 1. Overview

FELINO POS uses a modular architecture that reuses capabilities from the FELINO Ecosystem. Each module has a specific responsibility and can be reused by other FELINO applications.

FELINO POS acts as the application layer that integrates these modules into a Point of Sale system.

### Architecture Principles

1. Reusable modules.
2. Independent module development.
3. Clear module interfaces.
4. Replaceable implementations.
5. Loose coupling.
6. Centralized configuration.
7. Independent testing.
8. Version compatibility.

## 2. Module Registry

| Module ID | Module Name | Responsibility |
|---|---|---|
| FELINO-CORE | felino.core | Application core |
| FELINO-DB | felino-database | Database access |
| FELINO-AI | felino-ai | AI integration |
| FELINO-OCR | felino-ocr | Document OCR |
| FELINO-CAMERA | felino-camera | Camera acquisition |
| FELINO-PARSER | felino-parser | Document parsing |
| FELINO-STORAGE | felino-storage | File storage |
| FELINO-AUTH | felino-auth | Authentication and authorization |
| FELINO-LOG | felino-logger | Application logging |
| FELINO-API | felino-api | API utilities |

Repository sources, versions, and installation methods are maintained in `module-registry.yaml`, separately from business requirements.

## 3. Module Specifications

### 3.1 FELINO CORE

**ID:** FELINO-CORE

Central application core responsible for coordinating application modules.

Features:
- Module registration and initialization.
- Module configuration.
- Dependency and lifecycle management.
- Module health status.
- Interface registration.

Expected Go interface:

```go
type Module interface {
    Name() string
    Version() string
    Initialize(config Config) error
    Start() error
    Stop() error
}
```

All application modules are coordinated through the core. This interface is a proposed contract and must be reconciled with the actual core implementation.

### 3.2 FELINO DATABASE

**ID:** FELINO-DB

Provides database access and data management.

Features:
- PostgreSQL connection and configuration.
- Query execution and transaction management.
- Schema and migration management.
- Connection pooling.
- Repository abstraction.

Target database: Neon PostgreSQL.

Critical financial and inventory operations must support database transactions.

### 3.3 FELINO AI

**ID:** FELINO-AI

Provides AI capabilities through configurable providers.

Features:
- OpenRouter integration.
- Model and provider selection.
- Prompt management.
- Structured JSON output.
- Response validation and error handling.
- Token usage reporting.

Use cases:
- Product identification and name normalization.
- Document classification.
- OCR text interpretation.
- Ambiguous item matching.

AI output must be validated before business use. AI must not independently approve goods receiving or modify financial records.

### 3.4 FELINO OCR

**ID:** FELINO-OCR

Extracts text and document information from images.

Features:
- Image input and preprocessing.
- OCR execution and text extraction.
- Bounding box and confidence information.
- Language configuration.
- OCR result export.

Supported documents include delivery notes, purchase invoices, receipts, product labels, and other business documents.

Expected output:

```json
{
  "status": "success",
  "text": "Extracted document text",
  "blocks": [],
  "confidence": 0
}
```

### 3.5 FELINO CAMERA

**ID:** FELINO-CAMERA

Provides camera acquisition capabilities.

Features:
- Browser camera access.
- Image capture and preview.
- Image compression and rotation.
- File upload.
- Camera permission handling.

Use cases include delivery note capture, receipt capture, product photos, and inventory documentation.

Must support mobile and desktop browsers. Original captured images must remain available for verification.

### 3.6 FELINO PARSER

**ID:** FELINO-PARSER

Converts raw OCR output into structured business information.

Features:
- Text normalization.
- Supplier and document header extraction.
- Document number and date extraction.
- Item line, quantity, and unit extraction.
- Schema mapping and validation.

Expected output:

```json
{
  "document_type": "delivery_note",
  "document_number": "SJ-001",
  "document_date": "2026-12-29",
  "supplier": {
    "name": "Example Supplier"
  },
  "items": [
    {
      "description": "Product A",
      "quantity": 10,
      "unit": "PCS"
    }
  ]
}
```

Requirements:
- Preserve original OCR text.
- Support configurable document schemas.
- Allow parser corrections.
- Separate extraction from business approval.
- Support different supplier document layouts.

### 3.7 FELINO STORAGE

**ID:** FELINO-STORAGE

Manages file storage and document retrieval.

Features:
- Image upload and retrieval.
- File metadata management.
- Storage provider abstraction.
- Authorized file deletion.
- Storage URL management.

Database stores file metadata and storage references. Large binary files should not be stored directly in ordinary business transaction tables.

### 3.8 FELINO AUTH

**ID:** FELINO-AUTH

Manages user identity and permissions.

Features:
- User and role management.
- Permission checking.
- Session management.
- Access control.

Initial roles: Administrator, Supervisor, Cashier, Warehouse Operator, and Inventory Manager.

Financial transactions and stock approvals must enforce appropriate permissions.

### 3.9 FELINO LOGGER

**ID:** FELINO-LOG

Provides centralized application logging and diagnostics.

Features:
- Structured and error logging.
- Module status.
- Request logging.
- Transaction tracing.
- Debugging support.

### 3.10 FELINO API

**ID:** FELINO-API

Provides reusable API infrastructure.

Features:
- HTTP routing.
- Request validation.
- Response formatting.
- Error handling and middleware.
- API documentation.
- Health endpoints.

## 4. Module Dependency Map

```mermaid
flowchart TD
    CORE[FELINO CORE]
    CORE --> DB[Database]
    CORE --> AI[AI]
    CORE --> OCR[OCR]
    CORE --> CAM[Camera]
    CORE --> PARSER[Parser]
    CORE --> STORAGE[Storage]
    CORE --> AUTH[Auth]
    CORE --> LOG[Logger]
    CORE --> API[API]

    CAM --> OCR
    OCR --> PARSER
    PARSER --> AI
    PARSER --> DB
    STORAGE --> DB
    AUTH --> API
```

## 5. FELINO POS Integration

| Business Feature | Required Modules |
|---|---|
| POS | CORE, DB, AUTH, API |
| Cashbox | CORE, DB, AUTH, LOG |
| Inventory | CORE, DB, API |
| Goods Receiving | CORE, DB, OCR, PARSER |
| Document Capture | CAMERA, STORAGE |
| Product Matching | AI, DB |
| Document Classification | OCR, PARSER, AI |
| Reporting | DB, API, LOG |

## 6. Document Processing Pipeline

```mermaid
flowchart TD
    A[Capture Delivery Note]
    B[Store Original Image]
    C[OCR Processing]
    D[Raw Text]
    E[Parser]
    F[Structured JSON]
    G[AI Product Matching]
    H[Operator Review]
    I[Goods Receiving Approval]
    J[Update Inventory]

    A --> B --> C --> D --> E --> F --> G --> H --> I --> J
```

The operator must review extracted information. Inventory is updated only after authorized approval.

## 7. Module Integration Contract

Each module must provide:
- Module identifier, name, and version.
- Description and public interfaces.
- Configuration schema.
- Dependencies.
- Initialization and shutdown behavior.
- Health check.
- Error definitions.
- Documentation and tests.

Modules should follow semantic versioning:
- MAJOR: breaking interface changes.
- MINOR: backward-compatible features.
- PATCH: backward-compatible fixes.

The application must validate module compatibility during initialization.

## 8. Repository Configuration

Repository URL, version, source type, and installation details are maintained in `module-registry.yaml`. Do not hardcode repository locations in business logic.

## 9. Development Guidelines

1. Do not duplicate an existing FELINO module without a technical reason.
2. Prefer reusable interfaces over direct implementation dependencies.
3. Keep business logic inside the application domain.
4. Keep infrastructure logic inside reusable modules.
5. Test each module independently.
6. Document every integration.
7. Return meaningful errors when modules fail.
8. Make external providers replaceable through adapters.
9. Store credentials in environment configuration, never in source control.
10. Use database transactions to preserve financial and inventory consistency.

## 10. Future Module Expansion

| Module | Purpose |
|---|---|
| FELINO-YOLO | Object detection |
| FELINO-BARCODE | Barcode recognition |
| FELINO-REPORT | Reporting engine |
| FELINO-WORKFLOW | Business workflow |
| FELINO-NOTIFY | Notifications |
| FELINO-ACCOUNTING | Accounting integration |
| FELINO-PRINT | Receipt and document printing |
| FELINO-SYNC | Offline synchronization |

These modules can be introduced without changing the fundamental application architecture.

## 11. Definition of Done

A module is integrated when:
- It can be initialized and configured.
- Required dependencies are available.
- Public interfaces work as documented.
- Integration tests pass.
- Errors are handled correctly.
- The application can use its capabilities.
- Documentation is updated.

---

**End of Module Specification**
