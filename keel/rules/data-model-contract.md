# Data Model Contract

Before implementing any feature phase that creates a UI for an entity (a list page, a dropdown, a form field), confirm that entity has:

1. A backend model (struct, class, or equivalent)
2. A database table or persistent storage schema
3. A documented API route in `docs/api-contract.md` (or equivalent API documentation)

If the entity exists only as an enum value, a string field on another model, or a hardcoded list in the frontend, it does **not** qualify as a backend entity.

## Stop Condition

If the required backend model, table, or API route does not exist, stop and file a scope expansion request. Do not:

- Substitute a different entity's data as a proxy
- Hardcode placeholder data in the UI
- Create the backend entity without explicit human approval (it is out of scope for the current phase)

This rule catches missing entities at **planning time** — before a phase starts — complementing `api-contract.md` which catches missing routes at implementation time.
