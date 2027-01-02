package access

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

var PermissionKeys = strings.Fields(`business.view branches.manage locations.manage entitlements.view payments.settings.manage
catalogue.view catalogue.manage catalogue.import catalogue.export catalogue.media.manage catalogue.identifiers.manage barcode.print
inventory.view inventory.view_other_branches inventory.cost.view inventory.valuation.view inventory.trace.view
suppliers.view suppliers.manage purchasing.view purchasing.create purchasing.approve purchasing.issue receiving.post supplier_returns.create supplier_returns.approve supplier_returns.dispatch
transfers.view transfers.request transfers.approve transfers.allocate transfers.dispatch transfers.receive transfers.resolve_loss
counts.create counts.enter counts.review counts.reconcile counts.assign counts.cancel adjustments.create adjustments.approve adjustments.post inventory.quarantine.manage
sales.fulfill sales.return credit.view credit.issue credit.limits.manage credit.exceptions.approve credit.receipts.post credit.writeoff.approve
supplier_finance.view supplier_finance.post reports.inventory.view reports.sales.view reports.margin.view reports.credit.view reports.export
staff.manage roles.manage approvals.manage audit.view ownership.transfer profile.update inventory.period.close devices.manage labels.templates.manage inventory.opening.create inventory.opening.approve inventory.opening.post`)

type RoleDefinition struct {
	Key, Name   string
	Permissions []string
}

func OwnerOnlyPermission(key string) bool {
	return key == "ownership.transfer" || key == "profile.update"
}

func DefaultRoles() []RoleDefinition {
	admin := []string{}
	for _, key := range PermissionKeys {
		if !OwnerOnlyPermission(key) {
			admin = append(admin, key)
		}
	}
	return []RoleDefinition{
		{"owner", "Business Owner", PermissionKeys},
		{"administrator", "Business Administrator", admin},
		{"inventory-manager", "Inventory Manager", strings.Fields(`business.view catalogue.view catalogue.manage catalogue.import catalogue.export catalogue.media.manage catalogue.identifiers.manage barcode.print inventory.view inventory.view_other_branches inventory.cost.view inventory.valuation.view inventory.trace.view purchasing.view suppliers.view transfers.view transfers.request transfers.approve transfers.allocate transfers.dispatch transfers.receive transfers.resolve_loss counts.create counts.enter counts.review counts.reconcile counts.assign counts.cancel adjustments.create adjustments.approve adjustments.post inventory.quarantine.manage reports.inventory.view reports.export devices.manage labels.templates.manage inventory.period.close`)},
		{"branch-manager", "Branch Manager", strings.Fields(`business.view inventory.view inventory.view_other_branches inventory.cost.view inventory.trace.view catalogue.view barcode.print purchasing.view purchasing.approve receiving.post suppliers.view transfers.view transfers.request transfers.approve transfers.allocate transfers.dispatch transfers.receive counts.create counts.enter counts.review counts.reconcile counts.assign counts.cancel adjustments.create adjustments.approve adjustments.post inventory.quarantine.manage credit.view credit.issue credit.receipts.post credit.exceptions.approve reports.inventory.view reports.sales.view reports.margin.view reports.credit.view audit.view devices.manage`)},
		{"purchasing-officer", "Purchasing Officer", strings.Fields(`business.view catalogue.view inventory.view inventory.cost.view suppliers.view suppliers.manage purchasing.view purchasing.create purchasing.issue transfers.view transfers.request reports.inventory.view`)},
		{"stock-clerk", "Stock Clerk", strings.Fields(`business.view catalogue.view inventory.view barcode.print purchasing.view receiving.post transfers.view transfers.allocate transfers.dispatch transfers.receive counts.create counts.enter adjustments.create`)},
		{"cashier", "Cashier", strings.Fields(`business.view catalogue.view inventory.view inventory.view_other_branches sales.fulfill sales.return credit.issue`)},
		{"auditor", "Auditor", strings.Fields(`business.view catalogue.view inventory.view inventory.cost.view inventory.valuation.view inventory.trace.view suppliers.view purchasing.view transfers.view counts.review credit.view supplier_finance.view audit.view reports.inventory.view reports.sales.view reports.margin.view reports.credit.view reports.export`)},
	}
}

func SyncPermissions(ctx context.Context) error {
	for _, key := range PermissionKeys {
		_, _, err := model.FirstOrCreate[models.Permission](ctx, db.Values{"key": key}, db.Values{"id": services.From(ctx).Snowflake.Generate().Int64(), "module": strings.SplitN(key, ".", 2)[0], "description": strings.ReplaceAll(key, ".", " ")})
		if err != nil {
			return err
		}
	}
	return nil
}

func seedRoles(ctx context.Context, businessID int64) (models.Role, error) {
	var owner models.Role
	if err := SyncPermissions(ctx); err != nil {
		return owner, err
	}
	for _, definition := range DefaultRoles() {
		role := models.Role{ID: newID(ctx), BusinessID: businessID, Key: definition.Key, Name: definition.Name, IsOwner: definition.Key == "owner", Revision: 1}
		if err := model.Create(ctx, &role); err != nil {
			return owner, err
		}
		grants := make([]models.RolePermission, 0, len(definition.Permissions))
		for _, key := range definition.Permissions {
			grant := models.RolePermission{ID: newID(ctx), BusinessID: businessID, RoleID: role.ID, PermissionKey: key}
			grants = append(grants, grant)
		}
		if err := model.InsertMany(ctx, grants); err != nil {
			return owner, err
		}
		if role.IsOwner {
			owner = role
		}
	}
	return owner, nil
}
