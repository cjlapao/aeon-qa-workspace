# Architecture

`cmd/orders` places a demo order. `internal/order` is the one place the flow lives:

    order.Place -> validateOrder -> reserveAll (inventory.Reserve)
                -> billing.ChargePayment (gateway.Authorize, ledger.Record)
                -> notify.OrderConfirmed / OrderFailed

Rules the code relies on:

- A charge carries an idempotency key made from the order id and the attempt number. The ledger refuses a key it has seen, so a retried
  attempt records once. A new attempt number is a new charge.
- A failure after stock was reserved gives the stock back (`releaseAll`). Do not add a path that returns early after `reserveAll` without it.
- Money is in cents (int64). Refunds are negative ledger entries keyed `refund:<order>`; one refund per order.
- Packages depend downward only: order -> billing, inventory, notify -> ledger. Nothing imports `order`.
