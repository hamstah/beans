---
# beans-r7oc
title: Resynchronize slow subscribers after core event overflow
status: todo
type: task
priority: deferred
created_at: 2026-03-13T17:49:10Z
updated_at: 2026-12-13T10:13:48Z
parent: beans-oyic
---

beans-x0zh improved delivery in the GraphQL resolvers. The upstream `fanOut` in `pkg/beancore/watcher.go` still logs and drops events when a subscriber’s buffer fills. A missed delta can leave the UI stale even after the consumer catches up.

Signal overflow and let that subscriber resynchronize without blocking other subscribers. Extend `TestFanOut_DropsEventsForSlowSubscriber` and cover recovery through `BeanChanged`, including a missed deletion.
