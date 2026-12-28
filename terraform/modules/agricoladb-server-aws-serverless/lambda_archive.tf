data "github_release" "agricoladb_server" {
  owner       = "AgricolaDevJP"
  repository  = "agricoladb-server"
  retrieve_by = "latest"
}

locals {
  archive_filename = "agricoladb-server-lambda_${var.lambda_architecture}.zip"
  archive_download_url = [
    for asset in data.github_release.agricoladb_server.assets :
    asset if asset.name == local.archive_filename
  ][0].browser_download_url
}

resource "terraform_data" "server_lambda_archive" {
  triggers_replace = timestamp()

  provisioner "local-exec" {
    interpreter = ["bash", "-eu", "-o", "pipefail", "-c"]
    command     = <<-EOT
      archive="agricoladb-server-lambda.zip"
      wget "$download_url" -nv -O "$archive"
      gh attestation verify "$archive" --repo "$repository"
    EOT
    environment = {
      download_url = local.archive_download_url
      repository   = "AgricolaDevJP/agricoladb-server"
    }
  }
}
