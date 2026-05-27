#!/bin/bash

echo "=== Webhook Replay API - HTTP Examples ==="
echo ""

echo "1. Health Check"
echo "curl http://localhost:8080/health"
echo ""

echo "2. Create Developer App"
echo 'curl -X POST http://localhost:8080/api/v1/apps \
  -H "Content-Type: application/json" \
  -d '\''{"name":"Test App","description":"Test","app_key":"test_key","app_secret":"test_secret","customer_level":1}'\'''
echo ""

echo "3. List Developer Apps"
echo "curl http://localhost:8080/api/v1/apps"
echo ""

echo "4. Get Developer App by ID"
echo "curl http://localhost:8080/api/v1/apps/1"
echo ""

echo "5. Create Webhook Subscription"
echo 'curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '\''{"app_id":"app_a1b2c3d4","event_type":"order.created","target_url":"https://example.com/webhook","secret_key":"secret"}'\'''
echo ""

echo "6. List Webhook Subscriptions"
echo "curl http://localhost:8080/api/v1/subscriptions"
echo ""

echo "7. Get Subscriptions by App"
echo "curl http://localhost:8080/api/v1/subscriptions/app/app_a1b2c3d4"
echo ""

echo "8. Create Delivery Event"
echo 'curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '\''{"subscription_id":"sub_order_001","app_id":"app_a1b2c3d4","event_type":"order.created","target_url":"https://example.com/webhook","payload":"{}","signature":""}'\'''
echo ""

echo "9. List Delivery Events"
echo "curl http://localhost:8080/api/v1/events"
echo ""

echo "10. Get Failed Events"
echo "curl http://localhost:8080/api/v1/events/failed/app_a1b2c3d4"
echo ""

echo "11. Build Replay Jobs (Core API)"
echo 'curl -X POST http://localhost:8080/api/v1/replay/jobs/build \
  -H "Content-Type: application/json" \
  -d '\''{"event_ids":[],"priority":10}'\'''
echo ""

echo "12. Mark Replay Result (Core API)"
echo 'curl -X POST http://localhost:8080/api/v1/replay/jobs/job_xxx/mark-result \
  -H "Content-Type: application/json" \
  -d '\''{"result":"success","error_message":""}'\'''
echo ""

echo "13. List Replay Jobs"
echo "curl http://localhost:8080/api/v1/replay/jobs"
echo ""

echo "14. Query Failure Reports (Core API)"
echo "curl http://localhost:8080/api/v1/reports/failures?app_id=app_a1b2c3d4"
echo ""

echo "15. Generate Daily Report"
echo "curl http://localhost:8080/api/v1/reports/daily?app_id=app_a1b2c3d4"
echo ""

echo "16. List Reports"
echo "curl http://localhost:8080/api/v1/reports?app_id=app_a1b2c3d4"
echo ""

echo "17. List Retry Policies"
echo "curl http://localhost:8080/api/v1/retry-policies"
echo ""

echo "18. Create Retry Policy"
echo 'curl -X POST http://localhost:8080/api/v1/retry-policies \
  -H "Content-Type: application/json" \
  -d '\''{"policy_name":"test_policy","max_retries":3,"retry_interval_sec":60,"backoff_multiplier":2.0,"max_interval_sec":3600,"cooldown_period_sec":3600}'\'''
echo ""

echo "19. List Signature Checks"
echo "curl http://localhost:8080/api/v1/signature-checks"
echo ""

echo "=== End of Examples ==="
