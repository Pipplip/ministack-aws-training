# ministack-aws-training

Training project for an enterprise-oriented AWS application using Go, Terraform,
and MiniStack 1.5.46 as the local AWS simulator.

See [docs/architecture.md](docs/architecture.md) for the recommended
infrastructure design and simulator limitations. Development, test, stage, and
simulated prod use separate MiniStack account namespaces; they are not real AWS
accounts or production security boundaries.

## Local AWS simulator

Start MiniStack 1.5.46 with Docker Compose; it is exposed only on the local
machine at `http://127.0.0.1:4566`.

```sh
docker compose up -d
curl http://127.0.0.1:4566/_ministack/health
docker compose down
```

## Run the first serverless slice

The development slice needs Go 1.24+, Terraform 1.6+, and AWS CLI v2. First
start MiniStack with `docker compose up -d`, then build and test the Go Lambda
package and apply only the development Terraform root:

```sh
go test ./...
go run ./cmd/package-lambda

cd infra/terraform/environments/dev
terraform init
terraform apply
```

Terraform's default endpoint targets MiniStack on the local machine. If
Terraform itself runs in Docker, join the Compose network and set
`TF_VAR_ministack_endpoint_url=http://ministack:4566`; `127.0.0.1` inside a
Terraform container would point to that container, not MiniStack.

The following local-only example creates a Cognito user, obtains a JWT, and
calls the API. The credentials are synthetic MiniStack credentials, not AWS
credentials. The admin password flow is only a convenient CLI smoke-test path;
it is not a production client sign-in pattern. For a real client, use the
organization's OIDC provider with Authorization Code and PKCE.

```sh
export AWS_ACCESS_KEY_ID=100000000001
export AWS_SECRET_ACCESS_KEY=test
export AWS_DEFAULT_REGION=eu-central-1
unset AWS_SESSION_TOKEN AWS_PROFILE
MINISTACK=http://127.0.0.1:4566
POOL_ID=$(terraform output -raw user_pool_id)
CLIENT_ID=$(terraform output -raw user_pool_client_id)
API_URL=$(terraform output -raw api_base_url)
USERNAME=training@example.invalid

aws cognito-idp admin-create-user \
  --endpoint-url "$MINISTACK" --region "$AWS_DEFAULT_REGION" \
  --user-pool-id "$POOL_ID" --username "$USERNAME" \
  --user-attributes Name=email,Value="$USERNAME" Name=email_verified,Value=true \
  --message-action SUPPRESS
read -rsp "Local training password: " TRAINING_PASSWORD
printf '\n'
aws cognito-idp admin-set-user-password \
  --endpoint-url "$MINISTACK" --region "$AWS_DEFAULT_REGION" \
  --user-pool-id "$POOL_ID" --username "$USERNAME" \
  --password "$TRAINING_PASSWORD" --permanent
TOKEN=$(aws cognito-idp admin-initiate-auth \
  --endpoint-url "$MINISTACK" --region "$AWS_DEFAULT_REGION" \
  --user-pool-id "$POOL_ID" --client-id "$CLIENT_ID" \
  --auth-flow ADMIN_USER_PASSWORD_AUTH \
  --auth-parameters "USERNAME=$USERNAME,PASSWORD=$TRAINING_PASSWORD" \
  --query 'AuthenticationResult.IdToken' --output text)
ID=$(openssl rand -hex 16)
curl --fail-with-body -i -X POST "$API_URL/records" \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d "{\"id\":\"$ID\",\"value\":\"hello from MiniStack\"}"
curl --fail-with-body -i "$API_URL/records/$ID" \
  -H "Authorization: Bearer $TOKEN"
unset TOKEN TRAINING_PASSWORD
```

The expected responses are `201 Created` followed by `200 OK`. Reuse of the
same record ID returns `409 Conflict`; an unknown ID returns `404 Not Found`.
The development stack and its Terraform state are local training resources;
this example does not deploy to AWS.

## Architecture learning path

The serverless architecture in [the architecture guide](docs/architecture.md)
is the first learning milestone, not the only architecture this project will
cover. The goal is to understand, compare, and implement three common AWS
approaches using Terraform and the same Go application/API where practical:

| Approach | Example design | Main concepts to learn |
|---|---|---|
| Serverless (starting point) | API Gateway, Go Lambda, DynamoDB | Managed services, event-driven execution, IAM, scaling without server management |
| Container-based | Go service on ECS, load balancing, managed database | Images, task/service lifecycle, health checks, deployment and scaling |
| Classic cloud infrastructure (IaaS) | VPC, subnets, load balancer, EC2, managed database | Network design, instance operations, patching, capacity, and high availability |

For each approach, document its trade-offs in cost, security, reliability,
scaling, operations, and appropriate use cases. Keep alternative Terraform
configurations isolated so they can be applied and compared independently.
MiniStack is the local simulator, but its support and fidelity differ by AWS
service: verify each exercise against the
[MiniStack 1.5.46 capability documentation](https://github.com/ministackorg/ministack/blob/v1.5.46/README.md).
Where the simulator does not run real infrastructure behavior (for example,
full EC2 networking or a particular load-balancer path), document the gap and
use an explicitly authorized AWS sandbox only when needed. Never assume a
simulated resource proves production behavior.
