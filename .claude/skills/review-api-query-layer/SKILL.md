---
name: review-api-query-layer
description: Review repository SQL, filtering, sorting, field selection, and pagination behavior for a Go API.
---

Review the query layer with focus on:
- safe dynamic SQL
- parameter binding
- sort whitelist validation
- field selection whitelist validation
- pagination metadata
- stable ordering with tie-breaker
- search implementation and index usage

Flag:
- raw user input in SQL
- missing parameterization
- unsafe ORDER BY construction
- unstable pagination
- weak query param validation

Return:
1. strengths
2. weaknesses
3. concrete fixes
4. likely interview questions about this query layer
