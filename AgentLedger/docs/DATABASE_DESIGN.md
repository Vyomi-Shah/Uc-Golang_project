# AgentLedger — Database Design

## 1. Project Overview

AgentLedger is a multi-tenant SaaS platform designed to provide centralized identity management, access control, and governance for AI agents.

The platform enables organizations to register and manage AI agents, assign tools and permissions, define governance policies, process access requests, and maintain audit records.

The database design supports organizational isolation, role-based access control (RBAC), agent-level permissions, policy versioning, and auditability.

## 2. Database Technology

- **Database:** MongoDB
- **Database type:** NoSQL, document-oriented
- **Backend:** Go (Golang)
- **Database driver:** Official MongoDB Go Driver

The ER diagram represents the conceptual data model. The final MongoDB implementation may use embedded documents, references, or a combination of both depending on access patterns and data consistency requirements.

## 3. Entity Groups and Their Responsibilities

The entities in AgentLedger are organized into functional groups based on their responsibilities.

### 3.1 Organization and User Management

- **Organization:** Represents a tenant using the AgentLedger platform.
- **User:** Stores registered user information.
- **Org_Member:** Connects users with organizations.
- **Role:** Defines roles within an organization.
- **Permission:** Stores individual permissions.
- **role_permission:** Maps permissions to roles.
- **Member_role:** Assigns roles to organization members.

### 3.2 Workspace Management

- **workspace:** Represents a workspace belonging to an organization.
- **workspaceMember:** Manages user membership within a workspace.

### 3.3 Agent Registry and Tool Management

- **Agent:** Stores registered AI agent information.
- **AgentVersion:** Maintains agent version history.
- **Tool:** Represents tools that AI agents can use.
- **agent_tool:** Maps agents to their assigned tools.
- **Resource:** Represents resources that may be accessed by agents.
- **AgentPermission:** Defines permissions granted to individual agents.

### 3.4 Policy Management

- **Policy:** Stores governance policies.
- **policy_version:** Maintains policy version history.
- **policy_rule:** Stores individual rules belonging to a policy version.

### 3.5 Access Requests and Approvals

- **Access_request:** Records requests for access to agents or resources.
- **approval:** Stores approval or rejection decisions associated with access requests.

### 3.6 Audit and AI Reporting

- **AuditLog:** Records activities and events performed within the platform.
- **AI_Report:** Stores AI-generated summaries and analysis of audit information.

## 4. Relationships and Cardinality

The AgentLedger data model uses one-to-many and many-to-many relationships to represent organizational membership, role assignments, agent management, tool access, policy governance, and audit activities.

### 4.1 Organization and Identity Relationships

- An Organization can have multiple Org_Member records.
- A User can be associated with multiple Org_Member records.
- An Organization can define multiple Roles.
- An Org_Member can have multiple Member_role assignments.
- A Role can be assigned to multiple Org_Member records through Member_role.
- A Role can have multiple permissions through role_permission.
- A Permission can be associated with multiple Roles through role_permission.

### 4.2 Workspace Relationships

- An Organization can contain multiple workspaces.
- A workspace can have multiple workspaceMember records.
- A User can participate in multiple workspaces through workspaceMember.
- A workspace can be associated with multiple Policies, while a Policy can optionally belong to one workspace.

### 4.3 Agent Registry Relationships

- An Organization can register multiple Agents.
- A workspace can contain multiple Agents.
- A User can own multiple Agents.
- An Agent can have multiple AgentVersion records.
- An Organization can register multiple Tools.
- An Agent can be associated with multiple Tools through agent_tool.
- A Tool can be assigned to multiple Agents through agent_tool.
- An Organization can maintain multiple Resources.
- A workspace can contain multiple Resources.
- An Agent can have multiple AgentPermission records.

### 4.4 Policy Management Relationships

- An Organization can define multiple Policies.
- A Policy can have multiple policy_version records.
- A policy_version can contain multiple policy_rule records.

### 4.5 Access Request and Approval Relationships

- An Organization can receive multiple Access_request records.
- An Agent can be associated with multiple Access_request records.
- A User can submit multiple Access_request records.
- An Access_request can have multiple approval records.
- A User can review multiple approval records.

### 4.6 Audit and Reporting Relationships

- An Organization can have multiple AuditLog records.
- An AuditLog can optionally reference one Agent.
- An Agent can appear in multiple AuditLog records.
- An Organization can have multiple AI_Report records.
- A User can generate multiple AI_Report records.

These relationships support traceability, organizational governance, and controlled access to AI agents and their resources.
## 5. MongoDB Collection Design

AgentLedger will use MongoDB as its primary database. The conceptual entities in the ERD will be implemented as MongoDB collections, with each collection containing documents.

The following is the proposed collection structure. The final document fields and references will be refined during backend implementation.

### 5.1 Proposed Collections

| MongoDB Collection | Purpose |
|---|---|
| organizations | Stores organization and tenant information. |
| users | Stores registered user accounts. |
| org_members | Connects users to organizations. |
| roles | Stores organization-specific roles. |
| permissions | Stores available permissions. |
| role_permissions | Maps roles to permissions. |
| member_roles | Maps organization members to roles. |
| workspaces | Stores organization workspaces. |
| workspace_members | Stores workspace membership information. |
| agents | Stores registered AI agent details. |
| agent_versions | Maintains agent version history. |
| tools | Stores available tools. |
| agent_tools | Stores agent-tool assignments. |
| resources | Stores resources managed by organizations and workspaces. |
| agent_permissions | Stores permissions granted to agents. |
| policies | Stores governance policies. |
| policy_versions | Maintains policy version history. |
| policy_rules | Stores individual policy rules. |
| access_requests | Stores access requests submitted by users. |
| approvals | Stores approval and rejection decisions. |
| audit_logs | Stores platform activity and audit events. |
| ai_reports | Stores AI-generated audit summaries and reports. |

### 5.2 Document References

MongoDB supports references between documents using identifiers.

AgentLedger will primarily use references for relationships where records need to be managed independently.

Examples:

- An `org_members` document will reference a user and an organization.
- An `agents` document will reference its owning organization and may reference a workspace and owner.
- An `agent_tools` document will reference an agent and a tool.
- An `agent_versions` document will reference its associated agent.
- A `policy_versions` document will reference its parent policy.
- An `approvals` document will reference its access request and reviewing user.
- An `audit_logs` document will reference its organization and may reference an agent.

### 5.3 Embedding Strategy

Embedding will be considered for small pieces of data that are frequently accessed together and do not require independent lifecycle management.

For example, an agent document may contain a small configuration object, while its version history and tool assignments will be stored separately.

This approach helps avoid unnecessarily large documents and supports independent management of frequently changing records.

### 5.4 Tenant Isolation

AgentLedger is a multi-tenant platform. Each organization represents a separate tenant.

Organization-owned documents will contain an organization reference, such as `org_id`, wherever appropriate.

The Go backend will enforce tenant isolation by:

- Identifying the authenticated user and their organization membership.
- Checking whether the user is authorized to access the requested organization.
- Including the organization identifier in database queries for tenant-owned data.
- Validating ownership and relationships before performing updates or deletions.
- Preventing users from accessing another organization's records without authorization.

Tenant isolation will be enforced by the backend rather than relying only on frontend restrictions.

### 5.5 Indexing Strategy

Indexes will be introduced to improve query performance.

Potential indexes include:

- Unique index on user email, according to the account uniqueness policy.
- Index on `org_id` for organization-scoped collections.
- Compound index on `org_id` and relevant resource identifiers.
- Index on `agent_id` for agent-related records.
- Index on `policy_id` for policy version records.
- Index on `request_id` for approval records.
- Index on timestamps for audit log retrieval.

The exact indexes will be finalized after identifying the application's common query patterns.

### 5.6 MongoDB Identifier Mapping

MongoDB provides a built-in `_id` field for uniquely identifying each document.

The conceptual primary keys shown in the ERD will be mapped to MongoDB identifiers or retained as application-level identifiers, depending on implementation requirements.

The Go backend will use the official MongoDB Go Driver to interact with collections.
## 6. Security and Authorization Architecture

Security is a core component of AgentLedger. The platform is designed to ensure that users and AI agents can access only the organizations, workspaces, resources, and tools for which they have appropriate authorization.

### 6.1 Authentication

Authentication verifies the identity of a user before allowing access to protected platform features.

The planned authentication mechanism includes:

- Password hashing using bcrypt.
- User login with credential verification.
- JSON Web Tokens (JWT) for authenticated API access.
- Middleware in the Go backend to validate incoming authentication tokens.
- Protected API routes for authenticated operations.

Passwords will never be stored in plaintext.

### 6.2 Role-Based Access Control (RBAC)

AgentLedger will implement Role-Based Access Control to manage user permissions.

The authorization structure includes:

- **Role:** Defines a collection of access responsibilities.
- **Permission:** Represents an individual action that can be performed.
- **role_permission:** Connects roles with permissions.
- **Member_role:** Assigns roles to organization members.

A user may have different roles in different organizations. This allows permissions to be managed independently for each tenant.

### 6.3 Agent-Level Permissions

In addition to user-level RBAC, AgentLedger supports permissions assigned directly to AI agents.

The `AgentPermission` entity represents permissions granted to an individual agent.

This allows the platform to distinguish between:

- What a human user is authorized to do.
- What an AI agent is authorized to access or execute.

Agent permissions will be validated by the Go backend before protected agent operations are allowed.

### 6.4 Policy-Based Governance

The Policy Management module provides a structured way to define and maintain governance rules.

It includes:

- Policies associated with organizations and optionally workspaces.
- Policy versions to maintain the history of policy changes.
- Policy rules that represent individual governance conditions.

The backend will evaluate applicable policies as part of authorization and governance checks.

### 6.5 Access Requests and Approvals

The Access Request module provides a controlled workflow for requesting additional access.

The process involves:

1. A user submits an access request.
2. The backend records the request.
3. An authorized reviewer evaluates the request.
4. An approval record stores the decision.
5. The backend applies any resulting access change only after the required authorization checks.

An approval record does not automatically grant access. The backend must validate and enforce the resulting permission change.

### 6.6 Audit Logging

AgentLedger will maintain audit records for important platform activities.

Audit logs may capture:

- User and agent activities.
- Access attempts and authorization decisions.
- Permission changes.
- Tool assignments.
- Policy modifications.
- Access request and approval events.

Audit records will support accountability, monitoring, and investigation of security-related events.

### 6.7 AI Audit Assistant

AgentLedger includes an AI-assisted audit analysis component.

The AI assistant will help analyze audit information and generate summaries or reports.

Its responsibilities are limited to:

- Summarizing audit events.
- Identifying potentially unusual activity for human review.
- Generating audit reports.
- Helping users understand activity patterns.

**Important security principle:** The AI assistant will not independently grant, revoke, approve, or deny permissions. All authorization decisions remain under the control of the Go backend and its deterministic authorization logic.
## 7. Design Assumptions and Future Improvements

### 7.1 Design Assumptions

- Each Organization represents an independent tenant.
- Users may belong to multiple organizations.
- Roles and permissions are managed within organizational boundaries.
- AI agents may have individual permissions and assigned tools.
- Policies may be organization-wide or associated with a workspace.
- Audit records are maintained to support accountability and traceability.
- The Go backend is responsible for enforcing all authorization decisions.

### 7.2 Future Improvements

Potential future enhancements include:

- Advanced policy evaluation and rule engines.
- More detailed agent activity monitoring.
- Improved audit analytics and anomaly detection.
- Fine-grained resource-level permissions.
- Scalable audit log retention and archival.
- Additional security and compliance controls.

These improvements can be introduced as AgentLedger evolves beyond its initial implementation.