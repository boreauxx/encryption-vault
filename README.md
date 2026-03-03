# Vaultier — Encrypted Secrets Vault (Go CLI)

A secure, offline-first CLI password & secret manager that encrypts everything locally and supports fast lookup,
clipboard copy, and optional TOTP.

## Problem it solves

I want a lightweight alternative to full password managers for dev workflows (API keys, SSH snippets, database
credentials) that
works offline, is scriptable, and keeps secrets encrypted at rest.

## Core features

1. Encrypted storage (single vault file)
2. Master password unlock → derive key via Argon2id
3. AES-256-GCM encryption per entry (unique nonce per item)

## Commands

1. `vaultier add <name>`
2. `vaultier get <name>`
3. `vaultier list`
4. `vaultier rm <name>`
