# Inventory & Stock — Batch 2

The admin overview and inventory pages read workspace data from the database. The retired preview page and sample product fixtures have been removed. Empty workspaces show empty states; seeding inventory defaults does not create merchandise or stock.

## Run locally

```sh
go run . migrate
go run . db:seed inventory
npm run build:ssr
go run . queue:work
```

Keep the scheduler running in deployed environments for durable outbox retries and private-file cleanup. `go run . inventory:work` processes one bounded batch. `go run . inventory:reconcile` compares balances and branch valuations with the immutable ledger without changing stock.

Set a unique `SNOWFLAKE_NODE_ID` for every process generating IDs. Configure `INVENTORY_CLAMAV_ADDRESS` with a reachable ClamAV INSTREAM service before using image uploads. Images fail closed, remain private, and are attached only after validation and processing. Original uploads are never served by the inventory download routes.

## Workflows

- Catalogue: products, variants, retained SKU aliases, GTIN/Code 128 identifiers, versioned packs, categories, brands, branch assortments, private galleries, CSV previews/corrections and explicit image manifests.
- Procurement: suppliers, supplier product terms, independently approved purchase orders, partial deliveries, acceptance/quarantine/rejection, landed costs and linked supplier returns.
- Stock: approved opening stock, signed adjustments, bucket reclassification, lot expiry holds, business-wide recalls, serial custody and scoped movement tracing.
- Transfers: request, independent approval, reservation, partial dispatch, partial receipt and separately approved transit loss. A transfer can also move stock between locations in one branch.
- Stocktaking: full/category/ABC/selected-variant scopes, location freezes, zone assignments, blind observations, acknowledged event retries, recounts, independent review and approved reconciliation.
- Capture and printing: focused HID keyboard scans, manual entry, supported-browser camera capture, validated weight-parser profiles, immutable label snapshots and private PDF jobs.

Every stock mutation rechecks active membership and branch permission inside its transaction. Provisional active workspaces can operate under RBAC; billing verification is separate. Document revisions, payload-bound approvals, row locks, scoped idempotency keys, audit events and outbox records protect posting. Quantities use six decimal places; costs and carrying values use eight. IDs remain strings in browser payloads. Physical issue costing excludes the fixed carrying value already committed to transit; branch ownership totals include that transit stock.

Use the source document screen to request approval and post. Another authorized member must approve. Count creators and participants cannot reconcile their own count. Unobserved count lines require explicit zero acknowledgement; they are never silently treated as zero. The whole location remains frozen until successful reconciliation or supervised cancellation.

Label PDFs must be printed at actual size. Physical USB/Bluetooth scanner and printer certification remains a deployment check; browser tests cannot certify hardware. Sales rankings, customer credit, supplier settlement and advanced analytics belong to Batch 3.
