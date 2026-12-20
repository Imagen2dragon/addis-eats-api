# Addis Eats order API

## 1. Scope

Customers order food in Addis Ababa. A restaurant prepares the order and an assigned courier delivers it.

This branch covers the order contract on top of the Day 64 catalogue, images and authentication. Payments require a provider, database storage belongs to Module 5, horizontal scaling needs shared state, and a support assistant has no role in checkout. All four are out of scope.

## 2. People and status changes

Customers see purchases, restaurants see orders for their menu and couriers see assigned deliveries. The table lists possible next states for a participant. A dash means no move.

| Current | Customer | Restaurant | Assigned courier |
|---|---|---|---|
| placed | cancelled | accepted, cancelled | — |
| accepted | — | cooking, cancelled | cooking |
| cooking | — | — | on_the_way |
| on_the_way | — | — | delivered |
| delivered | — | — | — |
| cancelled | — | — | — |

The existing courier permission to start cooking is retained for compatibility. Assign a courier during acceptance or when starting cooking so delivery can proceed.

## 3. HTTP contract

All routes below use the /v1 prefix. Swagger UI is at /swagger/index.html.

| Route | Caller | Purpose |
|---|---|---|
| GET /health | Public | Check the server |
| POST /auth/login | Public | Obtain tokens |
| POST /auth/refresh | Refresh token holder | Rotate tokens |
| GET /dishes | Public | Browse menu |
| GET /dishes/{id} | Public | Read one dish |
| POST /dishes | Restaurant | Add dish |
| PATCH /dishes/{id} | Owner restaurant | Edit dish |
| POST /dishes/{id}/image | Owner restaurant | Set image |
| GET /dishes/{id}/image | Public | Fetch image |
| POST /orders | Customer | Place an order |
| GET /orders | Participant | List scoped orders |
| GET /orders/{id} | Participant | Read a receipt |
| PATCH /orders/{id} | Participant | Change status |

### POST /v1/orders

`{"area":"Bole","items":[{"dish_id":"d2","quantity":2}]}`

201 returns the order under `data` with Location pointing at its URL. Only the customer role may create orders. Invalid area, missing or duplicate dishes, mixed restaurants and out-of-range counts return 422 with field errors. Phone, prices, totals and legacy dish_ids are unknown fields.

### PATCH /v1/orders/{id}

`{"status":"cancelled"}` or, for a restaurant, `{"status":"accepted","courier_id":"u-cour1"}`.

200 returns the updated order under `data`. Missing or unrelated orders return 404. A target outside the role's permissions returns 403. Missing or unknown status, invalid courier, impossible moves and stale writes return 422.

Both writes use 400 for malformed JSON or unknown fields, 401 for invalid identity, 403 for wrong role, 413 for oversized bodies, 429 for rate limits and 500 for unexpected failures.

## 4. Data and rules

| Rule | Owner |
|---|---|
| One customer and one restaurant per order, optional courier | Handler resolves identities and checks dish ownership |
| 1–50 distinct dishes with 1–50 units each | Request validator |
| Each item belongs to one order and records its dish ID and original unit price | Handler snapshots catalogue prices, order store copies items |
| Subtotal is the sum of quantity times price in santim | Order domain |
| Total adds 5% service rounded down and area delivery, free delivery from 50,000 santim subtotal | Order domain and delivery package |
| Only participants can access an order | Policy and scoped store queries |
| Status must follow the table | Role policy, domain transition and store check under lock |

## 5. Request walkthrough

Follow PATCH from cmd/api/routes.go through middleware and authentication into orders.go. The handler loads the order, checks participation in policy.go, decodes the role-specific body and checks the target. internal/order validates the current state. The memory store checks that the prior status still matches under a write lock, saves a copy and returns control to the handler for a 200 response.

Operational constraints include bounded JSON bodies, server timeouts, rate limits, request IDs, private no-store responses and generic server errors. Restarting this single process clears orders.

## 6. Build plan

- Day 72, must — verify order creation, pricing, scoped reads and transition tests against Swagger.
- Day 73, must for the wider capstone — add a second advanced feature alongside images. Verify that notification failures cannot undo an order. Live streams and complaint classification remain future work.
- Day 74, should — review courier assignment, rehearse the demo and check the published examples against a fresh server.
