#!/usr/bin/env bash
# Deploys both APIs to Cloud Run, building the images with Cloud Build from
# each Dockerfile. Reads JWT_SECRET, DEMO_USER and DEMO_PASSWORD from .env and
# uses the active gcloud project unless GCP_PROJECT is set.
set -euo pipefail
cd "$(dirname "$0")/.."

GCLOUD=${GCLOUD:-gcloud}
PROJECT=${GCP_PROJECT:-$($GCLOUD config get project 2>/dev/null)}
REGION=${GCP_REGION:-us-central1}
[[ -n "$PROJECT" ]] || { echo "set a gcloud project first" >&2; exit 1; }
[[ -f .env ]] || { echo "create .env from .env.example first" >&2; exit 1; }
set -a; source .env; set +a

common=(--project "$PROJECT" --region "$REGION" --allow-unauthenticated
        --min-instances 0 --max-instances 1 --memory 256Mi --quiet)

"$GCLOUD" run deploy stats-api --source node-api "${common[@]}" \
  --set-env-vars "JWT_SECRET=$JWT_SECRET"

STATS_URL=$("$GCLOUD" run services describe stats-api --project "$PROJECT" --region "$REGION" --format 'value(status.url)')

"$GCLOUD" run deploy qr-api --source go-api "${common[@]}" \
  --set-env-vars "JWT_SECRET=$JWT_SECRET,DEMO_USER=$DEMO_USER,DEMO_PASSWORD=$DEMO_PASSWORD,STATS_API_URL=$STATS_URL"

QR_URL=$("$GCLOUD" run services describe qr-api --project "$PROJECT" --region "$REGION" --format 'value(status.url)')

echo "qr-api:    $QR_URL"
echo "stats-api: $STATS_URL"
