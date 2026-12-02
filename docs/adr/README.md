# Architecture Decision Records

This project uses [Architecture Design Records], or ADRs, to keep track of the
decisions made about the design of the API. [adr-tools] is used to manipulate
the ADR documents.

<!-- references -->

[Architecture Design Records]: http://thinkrelevance.com/blog/2011/11/15/documenting-architecture-decisions
[adr-tools]: https://github.com/npryce/adr-tools

## Index

* [1. Record architecture decisions](0001-record-architecture-decisions.md)
* [2. Document API changes](0002-document-api-changes.md)
* [3. Aggregate lifetime control](0003-aggregate-lifetime-control.md)
* [4. ADR process](0004-adr-process.md)
* [5. Routing of commands to processes](0005-routing-of-commands-to-processes.md)
* [6. Stateless aggregates and processes](0006-stateless-aggregates-and-processes.md)
* [7. Location of examples](0007-location-of-examples.md)
* [8. Location of testing features](0008-location-of-testing-features.md)
* [9. Immutable application and handler keys](0009-immutable-keys.md)
* [10. Handler timeout hints](0010-handler-timeout-hints.md)
* [11. Message timing information](0011-message-timing-information.md)
* [12. Comparison of Identifiers](0012-identifier-comparison.md)
* [13. Aggregate and process instance existence checks](0013-instance-exists-check.md)
* [14. Applying historical events to aggregate instances](0014-apply-historical-events-to-aggregates.md)
* [15. Routing unrecognized messages](0015-routing-unrecognized-messages.md)
* [16. Automatic aggregate creation](0016-automatic-aggregate-creation.md)
* [17. Recreation of aggregate instances after destruction](0017-recreate-aggregate-after-destruction.md)
* [18. Compacting projection data](0018-projection-compaction.md)
* [19. Automatic process creation](0019-automatic-process-creation.md)
* [20. Constraints on Identifier Values](0020-identifier-constraints.md)
* [21. Remove handler timeout hints](0021-remove-handler-timeout-hints.md)
* [22. Remove CRUD application support](0022-remove-crud-application-support.md)
* [23. Message order guarantees](0023-message-order-guarantees.md)
* [24. Permanently end processes](0024-permanently-end-processes.md)
* [25. Prevent reverting ended processes](0025-prevent-reverting-ended-processes.md)
* [26. Event-stream based projection OCC](0026-event-stream-based-projection-occ.md)
* [27. Message type registry](0027-message-type-registry.md)
* [28. Self-marshaling types](0028-binary-marshaling.md)
* [29. Retain command idempotency keys](0029-retain-command-idempotency-keys.md)
* [30. Observe command outcomes via events](0030-observe-command-outcomes-via-events.md)
* [31. Require retries for idempotency-keyed commands](0031-require-retries-for-idempotency-keyed-commands.md)
* [32. Message ownership](0032-message-ownership.md)
* [33. Generic aggregate and process handlers](0033-generic-aggregate-and-process-handlers.md)
* [34. Process root mutation](0034-process-root-mutation.md)
* [35. Rename timeout to deadline](0035-rename-timeout-to-deadline.md)
* [36. Native UUID type](0036-native-uuid-type.md)
* [37. Expose message IDs](0037-expose-message-ids.md)
* [38. Sequential event observers](0038-sequential-event-observers.md)
* [39. Constraints on application-defined IDs](0039-application-defined-id-constraints.md)
* [40. Identity names start with a letter](0040-identity-names-start-with-a-letter.md)
* [41. Advancing projection checkpoint offsets](0041-advance-projection-checkpoint-offset.md)
* [42. New handlers receive historical events](0042-new-handlers-receive-historical-events.md)
