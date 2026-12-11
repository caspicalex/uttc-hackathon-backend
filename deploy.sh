set -a
source .env
set +a

gcloud run deploy uttc-hackathon-backend \
  --source . \
  --region $GOOGLE_CLOUD_LOCATION \
  --allow-unauthenticated \
  --add-cloudsql-instances $MYSQL_SOCKET \
  --env-vars-file env.prod.yaml
