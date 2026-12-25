Synchronizes client and server with prediction, rollback and reconcile.
Prediction works even with:
- 500ms ping and rolls back without issue
- desynchronized client/server clocks

Building a deterministic prediction model required test-driven development (TDD)
to lock down the domain rules before wiring up network synchronization.
