# Target-инстансы живут на target-инстансе Gemini — отдельный provider alias.
provider "gemini" {
  alias           = "target"
  url             = "https://gemini-stage.example.com"
  oidc_issuer_url = "https://keycloak.example.com/realms/example"
  client_id       = "gemini-terraform"
  client_secret   = var.gemini_client_secret
}

resource "gemini_target_instance" "stage_core" {
  provider     = gemini.target
  name         = "stage-core"
  project      = "billing"
  host         = "c-yyyy.rw.mdb.yandexcloud.net"
  port         = 6432
  ssl_mode     = "verify-full"
  restore_mode = "in_place"

  auth_type  = "vault"
  vault_path = "secret/data/db/stage-core"
}

resource "gemini_target_instance" "dev" {
  provider   = gemini.target
  name       = "dev"
  host       = "pg.dev.internal"
  restorable = false # временно запретить restore

  auth_type                 = "plain"
  plain_username            = "restorer"
  plain_password_wo         = var.dev_restorer_password
  plain_password_wo_version = 1
}
