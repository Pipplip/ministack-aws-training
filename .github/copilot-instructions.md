# Copilot Instructions

## Project

ministack-aws-training is a training project to learn AWS services and infrastructure as code using Terraform.
Use the project to learn how an enterprise-grade AWS environment is designed and
operated. Keep the implementation approachable for training, but do not replace
enterprise requirements with a toy architecture.
Use Ministack as the AWS simulator for the training environment. Verify which AWS
services and Terraform resources it supports before relying on them, and clearly
distinguish simulated resources from resources deployed to real AWS.
Pin the simulator to version 1.5.46. Use `docs/architecture.md` as the source of
truth for the selected baseline architecture and its explicitly documented
limitations.
Run MiniStack through the repository's root `compose.yaml`; keep it bound to
loopback and do not switch to an unpinned image or a standalone `docker run`.

## Learning goals and application

- Build the Go service described by `openapi/openapi.yaml`. Use idiomatic Go,
  context-aware I/O, explicit error handling, and tests for meaningful behavior.
- Treat `openapi/openapi.yaml` as the API contract and keep the Terraform API
  routes and Go handler behavior aligned with it.
- For local OIDC, use the per-environment Cognito User Pool simulated by
  MiniStack; do not build a custom JWT issuer or add another identity-provider
  container for the initial slice. The local admin password flow is only for
  smoke tests; never use it as a production client sign-in pattern.
- Use Terraform for AWS infrastructure. Do not create or change AWS resources
  manually when they should be managed by Terraform.
- Help the learner understand the work: briefly explain the AWS concepts,
  Terraform resources, and important design choices behind non-trivial changes.
  Keep explanations practical and beginner-friendly.
- Follow the architecture decisions in `docs/architecture.md`. Check the
  documented assumptions before implementation, and ask before changing a
  significant architectural choice or expanding the learning scope.
- Treat the current serverless design as the first milestone, not the only
  solution. Help the learner compare and eventually implement serverless,
  container-based, and classic IaaS architectures; keep alternatives isolated
  and explain their trade-offs and MiniStack fidelity limits.

## AWS and Terraform guidelines

- Apply enterprise practices for security, reliability, and operations: least
  privilege, private-by-default networking where applicable, encryption in
  transit and at rest, environment separation, centralized logs and metrics, and
  resilience appropriate to the service. Explicitly justify and secure public
  entry points. Make security and operational controls explicit rather than
  relying on defaults.
- Keep secrets out of source control, Terraform state outputs, and logs. Use
  appropriate secret-management and identity mechanisms, and never hardcode
  credentials.
- Use Terraform conventions suitable for team ownership: pin Terraform and
  provider versions, keep configuration reviewable, separate environments,
  protect and securely store state, and make changes through reviewed plans.
  Use reusable modules where they improve consistency without hiding important
  learning concepts.
- Keep development, test, stage, and simulated-prod configurations and
  Terraform state separate, even though they share one MiniStack Compose
  service. Use distinct synthetic MiniStack account IDs; never use real
  production credentials or data, or treat simulator accounts as production
  security boundaries. For future real AWS deployments, use distinct AWS
  accounts and deployment roles.
- Design for enterprise needs while explaining cost and complexity trade-offs.
  Identify resources with ongoing charges and avoid unnecessary duplication;
  do not compromise required security or reliability controls just to minimize
  cost.
- Keep the Go service, its configuration, and Terraform infrastructure aligned.
  Document interfaces, required settings, deployment steps, and operational
  assumptions in the relevant project documentation.
- Before applying infrastructure changes, inspect the Terraform plan and call
  out destructive or cost-impacting changes. Never apply or destroy AWS
  resources unless the user explicitly asks.
- Run `terraform fmt` and `terraform validate` for Terraform changes, and use
  `gofmt` and relevant Go tests for service changes when the tools are available.
  Do not claim resources were deployed unless an apply was explicitly requested
  and completed.
