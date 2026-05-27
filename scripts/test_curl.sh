#!/bin/bash

BASE_URL="http://localhost:8080"

echo "========================================="
echo "投放预算节奏建议服务 - CURL 测试示例"
echo "========================================="
echo ""

echo "1. 健康检查"
echo "-------------------------------------------"
curl -s "${BASE_URL}/health" | jq .
echo ""

echo "2. 创建广告计划"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/campaigns" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "618大促活动",
    "budget": 100000,
    "target_cpa": 50,
    "status": "active",
    "start_date": "2026-05-01T00:00:00Z",
    "end_date": "2026-05-31T00:00:00Z"
  }' | jq .
echo ""

echo "3. 获取所有广告计划"
echo "-------------------------------------------"
curl -s "${BASE_URL}/campaigns" | jq .
echo ""

echo "4. 获取单个广告计划"
echo "-------------------------------------------"
curl -s "${BASE_URL}/campaigns/1" | jq .
echo ""

echo "5. 创建预算周期"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/budget-periods" \
  -H "Content-Type: application/json" \
  -d '{
    "campaign_id": 1,
    "period_start": "2026-05-01T00:00:00Z",
    "period_end": "2026-05-31T00:00:00Z",
    "daily_budget": 3225.81,
    "total_budget": 100000
  }' | jq .
echo ""

echo "6. 获取计划的所有预算周期"
echo "-------------------------------------------"
curl -s "${BASE_URL}/budget-periods/campaign/1" | jq .
echo ""

echo "7. 导入消耗记录"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/spend-records" \
  -H "Content-Type: application/json" \
  -d '{
    "campaign_id": 1,
    "date": "2026-05-15T00:00:00Z",
    "amount": 3500,
    "description": "首页banner广告"
  }' | jq .
echo ""

echo "8. 批量导入消耗记录"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/spend-records/batch" \
  -H "Content-Type: application/json" \
  -d '{
    "records": [
      {"campaign_id": 1, "date": "2026-05-10T00:00:00Z", "amount": 3200, "description": "搜索推广"},
      {"campaign_id": 1, "date": "2026-05-11T00:00:00Z", "amount": 3800, "description": "信息流广告"},
      {"campaign_id": 1, "date": "2026-05-12T00:00:00Z", "amount": 4100, "description": "开屏广告"}
    ]
  }' | jq .
echo ""

echo "9. 获取计划的消耗记录"
echo "-------------------------------------------"
curl -s "${BASE_URL}/spend-records/campaign/1" | jq .
echo ""

echo "10. 获取计划总消耗"
echo "-------------------------------------------"
curl -s "${BASE_URL}/spend-records/campaign/1/total" | jq .
echo ""

echo "11. 导入转化记录"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/conversion-records" \
  -H "Content-Type: application/json" \
  -d '{
    "campaign_id": 1,
    "date": "2026-05-15T00:00:00Z",
    "conversion_count": 75,
    "revenue": 3750
  }' | jq .
echo ""

echo "12. 批量导入转化记录"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/conversion-records/batch" \
  -H "Content-Type: application/json" \
  -d '{
    "records": [
      {"campaign_id": 1, "date": "2026-05-10T00:00:00Z", "conversion_count": 68, "revenue": 3400},
      {"campaign_id": 1, "date": "2026-05-11T00:00:00Z", "conversion_count": 82, "revenue": 4100},
      {"campaign_id": 1, "date": "2026-05-12T00:00:00Z", "conversion_count": 88, "revenue": 4400}
    ]
  }' | jq .
echo ""

echo "13. 获取计划总转化数"
echo "-------------------------------------------"
curl -s "${BASE_URL}/conversion-records/campaign/1/total" | jq .
echo ""

echo "14. 创建素材状态"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/creative-statuses" \
  -H "Content-Type: application/json" \
  -d '{
    "campaign_id": 1,
    "creative_id": "C001-A",
    "status": "active",
    "impressions": 150000,
    "clicks": 4500
  }' | jq .
echo ""

echo "15. 获取计划素材数量"
echo "-------------------------------------------"
curl -s "${BASE_URL}/creative-statuses/campaign/1/count" | jq .
echo ""

echo "16. 获取活跃素材"
echo "-------------------------------------------"
curl -s "${BASE_URL}/creative-statuses/campaign/1/active" | jq .
echo ""

echo "17. 获取Pacing规则列表"
echo "-------------------------------------------"
curl -s "${BASE_URL}/pacing/rules" | jq .
echo ""

echo "18. 创建Pacing规则"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/pacing/rules" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "超支警告",
    "rule_type": "budget",
    "condition": "overspend",
    "threshold": 10,
    "action": "DECELERATE",
    "priority": 100,
    "weight": 1.0,
    "is_active": true
  }' | jq .
echo ""

echo "========================================="
echo "核心 API 测试"
echo "========================================="
echo ""

echo "19. [核心] Pacing 评估 - /pacing/evaluate/{campaign_id}"
echo "-------------------------------------------"
curl -s "${BASE_URL}/pacing/evaluate/1" | jq .
echo ""

echo "20. [核心] 获取 Pacing 建议 - /pacing/recommendations/{campaign_id}"
echo "-------------------------------------------"
curl -s "${BASE_URL}/pacing/recommendations/1?limit=5" | jq .
echo ""

echo "21. [核心] 获取最新建议"
echo "-------------------------------------------"
curl -s "${BASE_URL}/pacing/recommendations/1/latest" | jq .
echo ""

echo "22. [核心] 生成日报汇总 - /summaries/daily/{campaign_id}"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/summaries/daily/1?date=2026-05-15" | jq .
echo ""

echo "23. [核心] 获取计划的日报列表"
echo "-------------------------------------------"
curl -s "${BASE_URL}/summaries/daily/campaign/1?limit=10" | jq .
echo ""

echo "24. [核心] 获取最新日报"
echo "-------------------------------------------"
curl -s "${BASE_URL}/summaries/daily/campaign/1/latest" | jq .
echo ""

echo "25. [核心] 获取日报报告"
echo "-------------------------------------------"
curl -s "${BASE_URL}/summaries/daily/campaign/1/report" | jq .
echo ""

echo "26. 按日期范围查询日报"
echo "-------------------------------------------"
curl -s "${BASE_URL}/summaries/daily/query?campaign_id=1&start_date=2026-05-01&end_date=2026-05-15" | jq .
echo ""

echo "27. 批量生成所有计划日报"
echo "-------------------------------------------"
curl -s -X POST "${BASE_URL}/summaries/daily?date=2026-05-15" | jq .
echo ""

echo "========================================="
echo "其他 API 测试"
echo "========================================="
echo ""

echo "28. 更新广告计划"
echo "-------------------------------------------"
curl -s -X PUT "${BASE_URL}/campaigns/1" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "618大促活动(更新)",
    "budget": 120000
  }' | jq .
echo ""

echo "29. 获取计划状态"
echo "-------------------------------------------"
curl -s "${BASE_URL}/campaigns/1/status" | jq .
echo ""

echo "30. 获取当前预算周期"
echo "-------------------------------------------"
curl -s "${BASE_URL}/budget-periods/campaign/1/current" | jq .
echo ""

echo "31. 更新素材状态"
echo "-------------------------------------------"
curl -s -X PUT "${BASE_URL}/creative-statuses/1" \
  -H "Content-Type: application/json" \
  -d '{
    "campaign_id": 1,
    "creative_id": "C001-A",
    "status": "inactive",
    "impressions": 200000,
    "clicks": 6000
  }' | jq .
echo ""

echo "32. 删除素材状态"
echo "-------------------------------------------"
curl -s -X DELETE "${BASE_URL}/creative-statuses/1" | jq .
echo ""

echo "========================================="
echo "测试完成"
echo "========================================="
