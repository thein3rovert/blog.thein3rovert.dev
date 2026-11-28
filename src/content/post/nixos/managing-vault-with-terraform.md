---
title: "Vault guardrails: Terraform for structure, Vault for secrets"
description: "Giving my Vault the same treatment....Terraform owns the structure, Vault owns the values, and secrets never touch git."
publishDate: "28 november 2026"
tags: [vault, terraform, homelab, secrets]
---

So today I decided to sort out credentials in my homelab. It is something I have been taking lightly for the past few months. I do try to manage my application secrets properly, especially with NixOS, because everything ends up on GitHub by default. If I put a container credential in a Nix file and push it, that secret is out there. For that side I use agenix....it encrypts my secrets and only my SSH keys can decrypt them.

The infrastructure side was a different story. My Terraform credentials sit in HashiCorp Vault, which is fine, but Vault itself had no guardrails. No policies in code, no proper logins, just my root token pasted everywhere. Every change felt risky because I had no idea what Terraform would try to create or delete next.

So my goal was to give the Vault the same treatment....Terraform owning the structure, Vault owning the values. Mounts, policies and auth methods live in code, passwords and tokens never touch git.

## Starting with what already exists

My `secret/` mount and a couple of policies were already live, so the first job was importing them instead of recreating them. I added the resources to my module, then pulled each one into state. I keep the mount and the policies in their own files so I can see at a glance what Terraform owns.

`terraform/modules/vault/vault_mounts.tf`
```hcl
resource "vault_mount" "secret" {
  path    = "secret"
  type    = "kv"
  options = { version = "2" }
}
```
This declares my existing `secret/` mount so Terraform tracks it instead of trying to create a duplicate on the next apply.

`terraform/modules/vault/vault_policy.tf`
```hcl
resource "vault_policy" "proxmox_read" {
  name   = "proxmox-read"
  policy = <<EOT
path "secret/data/proxmox" {
  capabilities = ["read"]
}
EOT
}
```
One of my read policies....it lets a token read a single secret path and nothing else. I have one of these per secret my environments actually read.

Then the env side that wires it together. The provider logs in with AppRole instead of a static token.

`terraform/envs/vault/providers.tf`
```hcl
provider "vault" {
  address = var.vault_address
  auth_login {
    path = "auth/approle/login"
    parameters = {
      role_id   = var.approle_role_id
      secret_id = var.approle_secret_id
    }
  }
}
```
No token in here....every run mints a fresh SecretID and logs in with it, so there is nothing long-lived sitting on disk.

`terraform/envs/vault/versions.tf`
```hcl
terraform {
  required_version = ">= 1.6"
  required_providers {
    vault = {
      source  = "hashicorp/vault"
      version = "~> 4.0"
    }
  }
}
```
This pins my Terraform and provider versions so a future upgrade does not silently change behaviour under me.

`terraform/envs/vault/backend.tf`
```hcl
terraform {
  backend "gcs" {
    bucket = "mebucket"
    prefix = "terraform-state/vault"
  }
}
```
State lives in GCS with one prefix per env, so my laptop is not the only copy of it.

`terraform/envs/vault/terraform.tfvars`
```hcl
vault_address   = "http://vault.l.hereyougo.com"
approle_role_id = "<your-role-id>"
```
Just the address and the RoleID, which is public like a username. The SecretID is exported per run and never written to a file.

Then the imports, run from the env folder so Terraform finds the module block:

`terminal`
```bash
cd terraform/envs/vault
terraform import module.vault.vault_mount.secret secret
terraform import module.vault.vault_policy.rotation_reader rotation-reader
terraform import module.vault.vault_policy.rotation_writer rotation-writer
```
This pulls the live mount and policies into state. After this my plan showed no changes for them, only the new policy I still had to add.

## Humans get userpass, Terraform gets AppRole

I enabled AppRole with three roles....one for dev, one for prod, one admin for managing Vault itself. Each run mints a fresh SecretID and Terraform logs in with it, so there is no long-lived token sitting in a file any more.

```bash
export TF_VAR_approle_secret_id=$(vault write -f auth/approle/role/terraform-vault-admin/secret-id -format=json | jq -r .data.secret_id)
terraform plan
```

For my own logins I tried GitHub auth first since it was already enabled. I mapped my user, made it visible in the UI, generated a PAT with `read:org`, then when i tried to login with the token I got a "user is not part of required org".  This because on free tier you don't get a GitHub auth, my guess is that is only available for enterprise and I think it's just overkill for a homelab to have to enable GitHub organisation..haha. I dropped GitHub auth and enabled userpass with my name mapped to my new admin policy instead.

```bash
vault login -method=userpass username=<username>
```
## What I have now

My devShell which fetches credentials when I am actually logged in, and my daily login is a username and password while Terraform uses short-lived AppRole tokens. My root token is back in my password manager where it belongs..safe and sound.

For CI I will do the same AppRole pattern with a dedicated role per pipeline and single-use SecretIDs. My runners already read `secret/` paths, so I just need to scope each one to the secrets it needs and let the token expire after the run.

That's it for this post. Just a reminder to keep your secrets safe. Adios Amigos!!