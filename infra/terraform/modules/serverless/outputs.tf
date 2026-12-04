output "api_base_url" {
  description = "MiniStack path-based HTTP API endpoint."
  value       = "http://127.0.0.1:4566/_aws/execute-api/${aws_apigatewayv2_api.records.id}"
}

output "user_pool_id" {
  description = "Cognito User Pool ID for local sign-in."
  value       = aws_cognito_user_pool.records.id
}

output "user_pool_client_id" {
  description = "Cognito public app client ID."
  value       = aws_cognito_user_pool_client.records.id
}

output "jwt_issuer" {
  description = "JWT issuer configured on API Gateway."
  value       = "https://cognito-idp.${var.region}.amazonaws.com/${aws_cognito_user_pool.records.id}"
}
