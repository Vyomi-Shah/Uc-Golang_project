# AgentLedger

### Centralized Identity, Access Control & Governance for AI Agents

AgentLedger is a multi-tenant SaaS platform designed to help organizations register, manage, monitor, and govern AI agents through centralized identity management, access control, and policy enforcement.

The platform aims to provide organizations with visibility and control over their AI agents, their assigned tools, permissions, and activities.

## Project Objectives

- Centralized registration and management of AI agents.
- Organization and workspace-based management.
- Role-Based Access Control (RBAC) for users.
- Agent-level permissions and tool assignments.
- Governance policies with version history.
- Access request and approval workflows.
- Audit logging and activity monitoring.
- AI-assisted audit summaries and reporting.

## Technology Stack

| Component | Technology |
|---|---|
| Backend | Go (Golang), Gin |
| Database | MongoDB |
| Authentication | JWT, bcrypt |
| Frontend | React / Next.js |
| Styling | Tailwind CSS |
| Data Visualization | Recharts |
| AI Integration | Gemini |
| API Testing | Postman |
| Version Control | Git and GitHub |

## System Architecture

AgentLedger follows a backend-centered architecture.

The Go backend is responsible for authentication, authorization, policy enforcement, and database operations. The AI audit assistant is designed to analyze audit information and generate insights without independently making access-control decisions.

## Database Design

The database is designed around a multi-tenant organizational structure.

The conceptual ERD includes entities for:

- Organization and user management
- Workspace management
- Agent registry and tool management
- Policy management
- Access requests and approvals
- Audit logging and AI reporting

### Entity Relationship Diagram

The conceptual ER diagram is available in [`docs/AgentLedger_ERD.png`](docs/AgentLedger_ERD.png).

### Database Documentation

Detailed database design decisions, entity descriptions, relationships, MongoDB collection planning, and security assumptions are documented in [`docs/DATABASE_DESIGN.md`](docs/DATABASE_DESIGN.md).

## Security Approach

- Passwords are hashed using bcrypt.
- JWT is used for authenticated API access.
- Organization-level tenant isolation is enforced by the backend.
- Role and agent permissions are validated before protected operations.
- Audit logs support accountability and traceability.
- AI-generated insights do not replace backend authorization decisions.

## Project Status

**Phase 1 — Database Design:** Completed.

The initial conceptual ERD and database design documentation have been prepared.

**Upcoming Development:**
- MongoDB database setup.
- Go backend architecture and API development.
- Authentication and authorization implementation.
- Organization and workspace management.
- Agent registry and tool management.
- Policy enforcement and audit logging.
- AI-assisted audit reporting.

## Future Scope

AgentLedger is planned to evolve into a more comprehensive AI-agent governance platform with advanced policy evaluation, activity monitoring, anomaly detection, and fine-grained access controls.

## Author

Developed as a personal software engineering project.

---

*AgentLedger — Bringing identity, access control, and governance to AI agents.*