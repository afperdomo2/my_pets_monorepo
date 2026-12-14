terraform {
  # State remoto compartido por proyecto, separado por entorno.
  # El bucket tiene versioning y cifrado SSE habilitados.
  backend "s3" {
    bucket       = "afperdomo-my-pets-tfstate"
    key          = "staging/terraform.tfstate"
    region       = "us-east-2"
    encrypt      = true
    use_lockfile = true
  }
}
