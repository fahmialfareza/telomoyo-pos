# PostgreSQL Backup

Automated weekly backups run every Saturday at 17:00 UTC (Sunday 00:00 WIB) via GitHub Actions and are stored in Cloudflare R2.

The workflow installs `postgresql-client-18`; `pg_dump` must be the same major version as the server or newer, so it works against PostgreSQL 17 and 18.

## Setup

Add the following secrets to the GitHub repository under **Settings → Secrets and variables → Actions**:

| Secret                 | Description                                                                                                                                                                        |
| ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `RAILWAY_DATABASE_URL` | Public connection string for the production database: the Postgres service's `DATABASE_PUBLIC_URL`, pointing at the telomoyo-pos database. A `*.railway.internal` host won't work. |
| `R2_ACCOUNT_ID`        | Cloudflare account ID (found in the R2 dashboard)                                                                                                                                  |
| `R2_BUCKET`            | R2 bucket name where backups are stored (`telomoyo-pos-database-backup`)                                                                                                           |
| `R2_ACCESS_KEY_ID`     | R2 API token access key ID                                                                                                                                                         |
| `R2_SECRET_ACCESS_KEY` | R2 API token secret access key                                                                                                                                                     |

The R2 API token needs **Object Read & Write** permission on the target bucket.

`RAILWAY_DATABASE_URL` connects as `telomoyo_backup`, a read-only role, not as the superuser. That role can log in to the `telomoyo-pos` database only, reads its tables and sequences (including tables created later, through default privileges), defaults to read-only transactions, and is limited to 3 connections. To rotate its password: `ALTER ROLE telomoyo_backup PASSWORD '…'` as `postgres`, then update the secret.

### Encryption

Each dump is encrypted with [age](https://age-encryption.org) before upload, so a leaked R2 object or token does not expose tenant data. CI holds only the public key; the private key stays offline.

1. On your own machine: `brew install age`, then `age-keygen -o telomoyo-backup-key.txt`.
2. Store `telomoyo-backup-key.txt` in your password manager (offline copy too), then delete it from disk. Without it, backups cannot be restored.
   The current key is stored in the owner's macOS login Keychain as `telomoyo-pos backup age key`; restore with `AGE_IDENTITY_FILE=<(security find-generic-password -s "telomoyo-pos backup age key" -w)`.
3. Add the public key printed by `age-keygen` (`age1…`) as a repository **variable** (not a secret) named `BACKUP_AGE_RECIPIENT` under **Settings → Secrets and variables → Actions → Variables**.

The workflow fails instead of uploading if `BACKUP_AGE_RECIPIENT` is missing or malformed.

Use a bucket dedicated to this project. Backups are written to the un-namespaced `postgres/weekly/` prefix, and the retention step deletes everything under it older than 28 days, so a bucket shared with other projects would mix and prune their backups too.

## Manual Run

Trigger a backup on demand from the GitHub Actions tab:

1. Open **Actions → PostgreSQL Weekly Backup**.
2. Click **Run workflow** → **Run workflow**.

## Restore

### Prerequisites

- `postgresql-client` 18 or newer installed locally (`pg_dump`, `pg_restore`).
- `age` installed locally and the backup private key file (`AGE_IDENTITY_FILE`).
- A target database URL you control.

### Steps

**Option A — restore from a local file:**

```bash
RESTORE_DATABASE_URL="postgresql://user:pass@host:5432/targetdb" \
AGE_IDENTITY_FILE=path/to/telomoyo-backup-key.txt \
  ./scripts/restore-postgres.sh path/to/backup-20260504T020012Z.dump.gz.age
```

**Option B — download from R2 first, then restore:**

```bash
# Configure AWS CLI with R2 credentials
aws configure

# Download the backup
aws s3 cp \
  "s3://<R2_BUCKET>/postgres/weekly/backup-20260504T020012Z.dump.gz.age" \
  ./backup.dump.gz.age \
  --endpoint-url "https://<R2_ACCOUNT_ID>.r2.cloudflarestorage.com"

# Restore
RESTORE_DATABASE_URL="postgresql://user:pass@host:5432/targetdb" \
AGE_IDENTITY_FILE=path/to/telomoyo-backup-key.txt \
  ./scripts/restore-postgres.sh ./backup.dump.gz.age
```

Backups made before encryption was enabled (`*.dump.gz`) restore without `AGE_IDENTITY_FILE`. The restore script decrypts and decompresses the archive and calls `pg_restore --clean --if-exists`, which drops existing objects before recreating them. Point it at a staging or development database to avoid touching production.

## Verification

After a restore, run a quick sanity check against the target database:

```bash
psql "$RESTORE_DATABASE_URL" -c "\dt"                                # list tables
psql "$RESTORE_DATABASE_URL" -c "SELECT COUNT(*) FROM data_spaces;"  # spot-check row count
```

To verify a backup file without restoring:

```bash
age --decrypt --identity telomoyo-backup-key.txt backup.dump.gz.age | gunzip -c | pg_restore --list | head -40
```

## Backup Location

Backups are stored at:

```
s3://<R2_BUCKET>/postgres/weekly/backup-<YYYYMMDDTHHMMSSZ>.dump.gz.age
```

Objects under `postgres/weekly/` are protected by an R2 bucket lock rule for 27 days, so nobody (including a leaked CI token) can delete or overwrite a recent backup. The workflow deletes backups older than 28 days after each run. It also deletes any unencrypted `*.dump.gz` object left from before encryption was enabled.
