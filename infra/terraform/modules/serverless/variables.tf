variable "environment" {
  description = "Logical environment name."
  type        = string
}

variable "region" {
  description = "AWS region used by the environment."
  type        = string
}

variable "lambda_zip_path" {
  description = "Path to the packaged Linux Lambda binary."
  type        = string
}

variable "lambda_endpoint_url" {
  description = "DynamoDB endpoint passed to the Lambda. Empty for real AWS."
  type        = string
}
