#!/bin/bash

BASE_URL="http://localhost:8080/subscriptions"
CONTENT_TYPE="Content-Type: application/json"
USER_ID="60601fee-2bf1-4721-ae6f-7636e79a0cba"

declare -a SERVICES=("Yandex Plus" "Netflix" "Spotify" "Apple Music" "VK Combo" "Amazon Prime" "Google One" "Zoom Pro" "Slack" "Dropbox")

declare -a PRICES=(400 1200 500 450 300 700 250 600 350 400)

declare -a START_DATES=("01-2025" "02-2025" "03-2025" "04-2025" "05-2025" "06-2025" "07-2025" "08-2025" "09-2025" "10-2025")

for i in ${!SERVICES[@]}; do
  DATA=$(cat <<EOF
{
  "service_name": "${SERVICES[$i]}",
  "price": ${PRICES[$i]},
  "user_id": "$USER_ID",
  "start_date": "${START_DATES[$i]}"
}
EOF
)
  echo "Creating subscription: ${SERVICES[$i]}"
  curl -s -X POST $BASE_URL -H "$CONTENT_TYPE" -d "$DATA"
  echo
done

echo "Done!"
