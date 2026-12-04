terraform {
  required_version = ">= 1.6.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

locals {
  environment = "stage"
  account_id  = "100000000003"
  region      = "eu-central-1"
  endpoint    = var.ministack_endpoint_url
}

variable "ministack_endpoint_url" {
  description = "MiniStack URL, overridable when Terraform runs in Docker."
  type        = string
  default     = "http://127.0.0.1:4566"
}

provider "aws" {
  region     = local.region
  access_key = local.account_id
  secret_key = "test"

  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_region_validation      = true
  skip_requesting_account_id  = true

  endpoints {
    apigateway   = local.endpoint
    apigatewayv2 = local.endpoint
    cognitoidp   = local.endpoint
    dynamodb     = local.endpoint
    iam          = local.endpoint
    lambda       = local.endpoint
    logs         = local.endpoint
    sts          = local.endpoint
  }
}

module "serverless" {
  source = "../../modules/serverless"

  environment         = local.environment
  region              = local.region
  lambda_zip_path     = "${path.root}/../../../../build/lambda.zip"
  lambda_endpoint_url = "http://localhost:4566"
}

output "api_base_url" {
  value = module.serverless.api_base_url
}

output "user_pool_client_id" {
  value = module.serverless.user_pool_client_id
}

output "user_pool_id" {
  value = module.serverless.user_pool_id
}

output "jwt_issuer" {
  value = module.serverless.jwt_issuer
}
