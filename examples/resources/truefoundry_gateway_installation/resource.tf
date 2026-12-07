# A self-hosted gateway plane, registered on the control plane with the URL it
# serves.
resource "truefoundry_gateway_installation" "gateway_eu" {
  name = "gateway-eu"
  url  = "https://gateway.example.com"

  # The control plane accepts gateway connections only from these addresses:
  # list every egress IP of the cluster the gateway runs in.
  allowed_ip_cidrs = ["203.0.113.10", "192.0.2.0/24"]
}

# The gateway plane authenticates with the token as TFY_API_KEY. Hand it over
# through a secret store rather than reading it from the state.
resource "vault_kv_secret_v2" "gateway_token" {
  mount = "secret"
  name  = "tfy-llm-gateway/gateway-eu"
  data_json = jsonencode({
    TFY_API_KEY = truefoundry_gateway_installation.gateway_eu.token
  })
}
