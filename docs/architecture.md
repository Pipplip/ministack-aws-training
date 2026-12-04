# Architecture

**Status:** Recommended baseline  
**Simulator:** MiniStack 1.5.46  
**Infrastructure as code:** Terraform

## Purpose and scope

This project is a training environment for enterprise-oriented AWS designs.
The serverless design below is the first baseline, not the only target
architecture. The long-term learning goal is to understand and implement
serverless, container-based, and classic IaaS approaches. The local system uses
MiniStack to emulate AWS APIs; it is not itself a production deployment or
proof of AWS production behavior.

The initial application provides authenticated record creation and retrieval.
It intentionally leaves out tenant isolation, updates, and listing to keep the
first end-to-end slice small. The design assumes records do not require
relational joins or multi-record SQL transactions. Revisit the database choice
if those become requirements.

## Recommended architecture

```mermaid
flowchart LR
    Client[Client] -->|OIDC sign-in| Cognito[MiniStack Cognito User Pool]
    Cognito -->|JWT| Client
    Client -->|Bearer JWT| API[API Gateway HTTP API]
    API -->|authorized routes| Lambda[Go Lambda<br/>provided.al2023]
    Lambda -->|execution role| DB[(DynamoDB Records table)]
    Lambda --> Logs[CloudWatch Logs]
    MiniStack[MiniStack 1.5.46<br/>local AWS API endpoint] -. emulates .-> API
    MiniStack -. emulates .-> Lambda
    MiniStack -. emulates .-> DB
    MiniStack -. emulates .-> Cognito
    MiniStack -. emulates .-> Logs
```

In the local environment, Docker Compose starts MiniStack from the root
`compose.yaml`. Terraform and the Go Lambda use its endpoint instead of real AWS
endpoints. MiniStack runs on port `4566`, bound to loopback; local calls use
HTTP, not production TLS. Keep the image pinned to
`ministackorg/ministack:1.5.46`; do not use `latest`.
MiniStack 1.5.46 reports an `AuthorizerPayloadFormatVersion` for JWT
authorizers, although that setting is for Lambda request authorizers. Terraform
ignores that non-applicable field to avoid a perpetual plan difference.

### Decisions

- **API:** Use API Gateway HTTP API (v2) and Lambda proxy integration. Require a
  JWT authorizer on both routes. Use a MiniStack Cognito User Pool as the local
  OIDC issuer; it exercises the same AWS service boundary without adding a
  separate identity-provider container. A future real AWS deployment can
  replace the issuer with the organization's OIDC provider.
- **Service:** Implement the API as a Go Lambda using the `provided.al2023`
  runtime and a Linux `bootstrap` executable. This keeps the service serverless
  and exercises the same API and function boundaries locally and on AWS.
- **Database:** Use a single DynamoDB table in on-demand billing mode, with
  `id` as its partition key. This fits record-oriented access and avoids
  managing database connections or a VPC. Every authenticated user shares the
  training dataset; authorization between users is out of scope for this first
  slice.
- **Networking:** Keep the initial Lambda out of a customer VPC; API Gateway
  and DynamoDB are managed services and do not require a NAT gateway for this
  access pattern. The API is public but authenticated. Use a private API instead
  if the eventual consumers are restricted to private networks.
- **Observability:** Emit structured application logs to CloudWatch Logs, set a
  retention period, and avoid logging credentials, tokens, or record contents.
- **OIDC learning path:** Use a Cognito User Pool provided by MiniStack as the
  local JWT issuer. This avoids introducing a second container and lets the API
  Gateway JWT authorizer validate tokens through the familiar AWS integration.
  The local CLI smoke test uses Cognito's admin password flow to obtain a test
  token; this is not a browser OIDC sign-in design. A real client should use
  the organization's identity provider and an authorization-code flow with
  PKCE.

### Initial API and data access

- `POST /records` creates a record with a client-supplied ID and value.
- `GET /records/{id}` retrieves a record by ID.

Each item has an `id` partition key, a string `value`, and a creation timestamp.
`POST` must not overwrite an existing ID; return a conflict instead. The
OpenAPI document at `openapi/openapi.yaml` is the contract for both routes.

## Security and operations

- Give the Lambda execution role only the required log actions and DynamoDB
  `GetItem` and `PutItem` permissions on this table.
- Use IAM roles in AWS; do not distribute AWS credentials to the application or
  callers. Use fake local credentials only when connecting to MiniStack.
- Require JWT validation before exposing the API. Apply request validation,
  bounded payload sizes, throttling, and explicit error responses. This first
  slice authenticates users but does not implement per-user authorization.
- Enable encryption at rest and point-in-time recovery for the real AWS
  deployment. These controls must be verified against AWS; their presence in a
  Terraform plan or simulator is not proof of effective protection.
- Keep Terraform state out of source control. Use local state only for the
  simulator. A real team-owned AWS deployment needs a separately secured remote
  state backend with locking, environment/account separation, reviewed plans,
  and a CI identity that uses short-lived credentials.
- Do not apply or destroy real AWS resources without explicit authorization.

## Environment separation

Development, test, stage, and prod are separate logical environments hosted by
one MiniStack 1.5.46 Docker Compose service. MiniStack supports account-scoped
resource state: use a distinct synthetic 12-digit `AWS_ACCESS_KEY_ID` for each
environment, and keep the region and Terraform state explicit for each one.
Never use real AWS credentials or production data in these environments.

| Environment | Target | State | Purpose |
|---|---|---|---|
| Development | MiniStack account namespace | Separate local state, excluded from Git | Individual development and integration |
| Test | MiniStack account namespace | Separate local state, excluded from Git | Automated and manual testing |
| Stage | MiniStack account namespace | Separate local state, excluded from Git | Release-candidate and acceptance testing |
| Prod (simulated) | MiniStack account namespace | Separate local state, excluded from Git | Practice production configuration and controlled promotion |

Use the same immutable application artifact as it is promoted through
development, test, stage, and simulated prod; vary only environment-specific
configuration. Keep a separate Terraform root, variables, provider credentials,
and state file for every environment. Do not rely on Terraform CLI workspaces
for isolation; explicit roots and state make the boundaries easier to inspect.
Before applying, verify the selected environment and simulated account ID.

These are logical namespaces, not separate Docker instances or production
security boundaries. MiniStack's account isolation is useful for practicing
environment-specific configuration, but it does not reproduce AWS account
isolation, high availability, or all service behavior. The simulated `prod`
environment is never a real production system. If the project later deploys to
AWS, use a dedicated AWS account and secured remote state for each environment,
with short-lived CI credentials and approval gates for stage and production.

## Terraform and local environment

Keep the first Terraform configuration small and readable under
`infra/terraform/`. It should define the API, JWT authorizer, Cognito user pool
and app client, Go Lambda, its execution role and log group, and the DynamoDB
table. Build a separate Cognito pool and app client in each simulated
environment. Keep the shared MiniStack endpoint separate from environment-specific
account credentials, and do not let simulator endpoint overrides leak into a
future real AWS provider configuration. Organize environments as separate roots
under
`infra/terraform/environments/{dev,test,stage,prod}/`, with shared modules only
where they reduce duplication without obscuring the resources.

Start and stop the simulator with `docker compose up -d` and `docker compose
down`. The Compose port binding exposes it only on the local machine. Use only
non-sensitive training data. Set `MINISTACK_AUTH=true` before starting Compose
to enable MiniStack's IAM authorization mode when testing IAM policies; verify
its version-specific behavior before relying on the result. Do not mount the
Docker socket unless the chosen Lambda execution mode requires it; access to
that socket is highly privileged.

## MiniStack compatibility and fidelity

The MiniStack 1.5.46 README documents Terraform compatibility, account and
region-scoped state (a 12-digit access key ID selects the account), API Gateway
v2 HTTP APIs with Lambda proxy integrations, Go support through the
`provided.al2023` Lambda runtime, DynamoDB operations needed for this design,
and CloudWatch Logs. These capabilities make this serverless design and its
logical environment namespaces a suitable local training target. See the
[MiniStack 1.5.46 README](https://github.com/ministackorg/ministack/blob/v1.5.46/README.md).

MiniStack is a local emulator, not AWS. Its single local process does not
reproduce AWS availability zones, managed-service durability, public TLS
termination, production identity federation, or all IAM and service behaviors.
Test application logic locally, but verify security, operational controls, and
service behavior in an appropriately authorized AWS environment before calling
the design production-ready.

## Revisit these decisions when

- Records need relational joins, SQL reporting, or cross-record transactions.
- The API must be private-only or use a specific enterprise identity provider.
- New access patterns require indexes, event processing, or larger data volumes.
- Deployment moves from local training to real AWS accounts and CI/CD.

## Alternative architectures to learn

Keep the serverless baseline intact as a comparison point, then implement the
other topologies as separate Terraform roots and document their trade-offs.
Reuse the Go service and API contract where it makes sense; do not force every
architecture into the same runtime or data model.

| Approach | Example topology | Key learning areas |
|---|---|---|
| Serverless | API Gateway → Go Lambda → DynamoDB | IAM, event-driven services, managed scaling, quotas, cold starts |
| Container-based | Load balancer → Go containers on ECS → managed database | Image builds, task roles, health checks, deployment strategies, container networking |
| Classic IaaS | Load balancer → EC2 instances in a VPC → managed database | Subnets, routes, security groups, instance lifecycle, patching, capacity and high availability |

Compare each approach for cost, security, reliability, scalability, operational
effort, and workload fit. MiniStack 1.5.46 documents real Docker-backed ECS
containers and RDS database containers, but API coverage does not guarantee
that every network or load-balancer path behaves as it does on AWS. Verify the
exact path before designing a hands-on exercise. EC2 and VPC API emulation is
not equivalent to operating real virtual machines or production networking;
record any simulator limitation and reserve real AWS experiments for an
authorized, cost-controlled sandbox.
