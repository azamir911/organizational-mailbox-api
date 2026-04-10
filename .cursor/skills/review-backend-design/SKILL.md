---
name: review-backend-design
description: Review backend schema, indexing, query strategy, and scalability decisions for a Go and PostgreSQL API.
---

Review the current design with focus on:
- schema correctness
- indexing strategy
- query scalability
- hierarchy metric handling
- pagination stability
- RBAC subtree filtering
- code review defensibility

Flag:
- runtime hierarchy computation
- missing indexes
- unsafe dynamic SQL
- non-deterministic sorting
- full-table-scan risks
- unnecessary complexity

Return:
1. strengths
2. weaknesses
3. concrete fixes
4. likely interview questions about this design
