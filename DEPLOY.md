# Deploy runbook (Google Cloud)

Two Cloud Run services + one Cloud SQL Postgres instance.

```
Internet ──> gateway (public, HTTP/REST)
                │  gRPC over TLS + Google ID token
                ▼
             flightservice (PRIVATE, gRPC)   ── only the gateway's identity may call it
                │  Cloud SQL connector (unix socket)
                ▼
             Cloud SQL (Postgres)
```

## Security model
- **flightservice** is deployed `--no-allow-unauthenticated` (private). Cloud Run
  rejects any request without a valid Google-signed identity token.
- **gateway** is granted `roles/run.invoker` on flightservice and mints an ID
  token (scoped to the backend URL) on every call — see `dialBackend()` in
  `cmd/gateway/main.go`. A direct call to the backend returns HTTP 403.
- Only the **gateway** is public; it is the single REST entrypoint.

## One-time setup
```bash
PROJECT_ID=<your-project>
REGION=europe-west1
gcloud config set project "$PROJECT_ID"
gcloud services enable run.googleapis.com sqladmin.googleapis.com \
  cloudbuild.googleapis.com artifactregistry.googleapis.com
gcloud artifacts repositories create flightapi --repository-format=docker --location="$REGION"

# Cloud SQL
gcloud sql instances create flightdb --database-version=POSTGRES_16 \
  --tier=db-f1-micro --edition=ENTERPRISE --region="$REGION"
gcloud sql databases create flightapi --instance=flightdb
gcloud sql users create flight --instance=flightdb --password=<DB_PASS>
CONN=$(gcloud sql instances describe flightdb --format='value(connectionName)')
```

## Build + deploy
```bash
# build both images (Google amd64 workers — no local cross-compile)
gcloud builds submit --config cloudbuild.yaml --substitutions _REGION="$REGION" .

# backend (private), connected to Cloud SQL via unix socket
gcloud run deploy flightservice \
  --image="$REGION-docker.pkg.dev/$PROJECT_ID/flightapi/flightservice" \
  --region="$REGION" --use-http2 --no-allow-unauthenticated \
  --add-cloudsql-instances="$CONN" \
  --set-env-vars="DATABASE_URL=postgres://flight:<DB_PASS>@/flightapi?host=/cloudsql/$CONN"

FS_URL=$(gcloud run services describe flightservice --region="$REGION" --format='value(status.url)')
SA=$(gcloud projects describe "$PROJECT_ID" --format='value(projectNumber)')-compute@developer.gserviceaccount.com

# let the gateway's identity call the private backend
gcloud run services add-iam-policy-binding flightservice --region="$REGION" \
  --member="serviceAccount:$SA" --role="roles/run.invoker"

# gateway (public), authenticates to the backend
gcloud run deploy gateway \
  --image="$REGION-docker.pkg.dev/$PROJECT_ID/flightapi/gateway" \
  --region="$REGION" --allow-unauthenticated \
  --set-env-vars="FLIGHT_SERVICE_AUDIENCE=$FS_URL"
```

## Teardown (stop all charges)
Cloud Run scales to zero (no cost idle); the **Cloud SQL instance bills while it
exists**, so delete it (or the whole project) when done.
```bash
gcloud sql instances delete flightdb --project="$PROJECT_ID"
gcloud run services delete gateway flightservice --region="$REGION"
# or nuke everything:
gcloud projects delete "$PROJECT_ID"
```
