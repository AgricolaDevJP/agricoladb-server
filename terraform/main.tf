terraform {
  required_version = ">= 1.4"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
    github = {
      source  = "integrations/github"
      version = "~> 6.0"
    }
  }

  backend "s3" {
    bucket = "agricoladevjp-terraform-states"
    region = "ap-northeast-1"
    key    = "AgricolaDevJP/agricoladb-server/terraform_states.tfstate"
  }
}

provider "aws" {
  region = "ap-northeast-1"
}

provider "github" {}
