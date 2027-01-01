#!/bin/sh
# GitHub runs this after every merge that changes the app. The checks passed before the merge.
set -eu
project=job-finder-519412
region=europe-west3
address=https://job-finder-647478851672.$region.run.app
registry=$region-docker.pkg.dev
image=$registry/$project/job-finder/app:$(git rev-parse --short HEAD)
export CLOUDSDK_CORE_PROJECT=$project CLOUDSDK_RUN_REGION=$region CLOUDSDK_CORE_DISABLE_PROMPTS=1

echo "build and upload $image"
docker build --quiet --tag "$image" .
gcloud auth print-access-token | docker login --username oauth2accesstoken --password-stdin "https://$registry"
docker push --quiet "$image"

# The old version still runs now, so a migration must never break the version before it.
echo "bring the tables up to date"
DATABASE_URL=$(gcloud secrets versions access latest --secret database-owner-url)
export DATABASE_URL
docker run --rm --env DATABASE_URL "$image" migrate

echo "put it online"
# The server has 512 MiB. With this limit Go cleans up in time, in place of being stopped.
old=$(gcloud run services describe job-finder --format=json | jq -r '.status.traffic[] | select(.percent == 100) | .revisionName')
gcloud run deploy job-finder --image "$image" --update-env-vars "WORK_QUEUE=projects/$project/locations/$region/queues/work,GOMEMLIMIT=400MiB"
gcloud run services update-traffic job-finder --to-latest # after going back, a deploy alone does not switch
if ! ./scripts/check-online.sh "$address"; then
	echo "That did not work, so go back to $old"
	gcloud run services update-traffic job-finder --to-revisions "$old=100"
	exit 1
fi
